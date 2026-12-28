package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"little-closet/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestClosetOwnerHeader(t *testing.T) {
	env := newTestEnv(t)
	env.addWardrobe(owner)

	assertItems := func(userID, closet string, want int) {
		t.Helper()
		response := env.mustRequest(http.StatusOK, userID, closet, "GET", "/clothing", nil)
		if got := len(response["items"].([]any)); got != want {
			t.Errorf("%s on closet %q sees %d items, want %d", userID, closet, got, want)
		}
	}

	env.mustRequest(http.StatusUnauthorized, "", owner, "GET", "/clothing", nil)

	// No header and your own ID both select your own closet.
	assertItems(owner, "", 1)
	assertItems(owner, owner, 1)
	assertItems(friend, "", 0)

	env.mustRequest(http.StatusForbidden, friend, owner, "GET", "/clothing", nil)

	// An invitation grants nothing until it is accepted.
	id, token := env.invite("viewer")
	env.mustRequest(http.StatusForbidden, friend, owner, "GET", "/clothing", nil)

	if status, response := env.accept(friend, token); status != http.StatusOK {
		t.Fatalf("accept invitation: status %d (%v)", status, response)
	}
	assertItems(friend, owner, 1)

	// The share is one-way, only for this closet and only for the user who accepted it.
	env.mustRequest(http.StatusForbidden, friend, stranger, "GET", "/clothing", nil)
	env.mustRequest(http.StatusForbidden, owner, friend, "GET", "/clothing", nil)
	env.mustRequest(http.StatusForbidden, stranger, owner, "GET", "/clothing", nil)

	env.mustRequest(http.StatusOK, owner, "", "DELETE", "/closet/shares/"+id, nil)
	env.mustRequest(http.StatusForbidden, friend, owner, "GET", "/clothing", nil)
}

func TestClosetRole(t *testing.T) {
	// The API doesn't expose the role, so read what the middleware resolves.
	resolve := func(env *testEnv, userID, closet string) (ownerID, role string) {
		router := gin.New()
		router.GET("/", func(c *gin.Context) {
			c.Set("neon_user_id", userID)
		}, auth.ClosetAccessMiddleware(env.queries), func(c *gin.Context) {
			ownerID, role = auth.CurrentClosetOwnerID(c), auth.CurrentClosetRole(c)
		})
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Closet-Owner-ID", closet)
		router.ServeHTTP(httptest.NewRecorder(), req)
		return ownerID, role
	}

	for _, shared := range []string{"viewer", "editor"} {
		t.Run(shared, func(t *testing.T) {
			env := newTestEnv(t)
			env.share(shared)
			if ownerID, role := resolve(env, owner, owner); ownerID != owner || role != "owner" {
				t.Errorf("own closet: got %q as %q, want %q as owner", ownerID, role, owner)
			}
			if ownerID, role := resolve(env, friend, owner); ownerID != owner || role != shared {
				t.Errorf("shared closet: got %q as %q, want %q as %s", ownerID, role, owner, shared)
			}
		})
	}
}

func TestViewerCannotWrite(t *testing.T) {
	env := newTestEnv(t)
	w := env.addWardrobe(owner)
	env.share("viewer")

	// Writes a viewer may call: none of them changes the shared closet.
	allowed := map[string]bool{
		"POST /demo/ai/generate-outfit":       true,
		"POST /ai/generate-outfit":            true,
		"POST /closet/shares":                 true,
		"POST /closet/invitations/accept":     true,
		"DELETE /closet/shares/:id":           true,
		"DELETE /closet/shares/:id/permanent": true,
	}

	// Walk the registered routes so a new write route is covered by default.
	checked := 0
	for _, route := range env.router.Routes() {
		path := strings.TrimPrefix(route.Path, "/api/v1")
		if route.Method == "GET" || allowed[route.Method+" "+path] {
			continue
		}
		checked++
		path = strings.Replace(path, ":id", w.itemID, 1)
		if status, response := env.request(friend, owner, route.Method, path, gin.H{}); status != http.StatusForbidden {
			t.Errorf("%s %s: status %d, want 403 (%v)", route.Method, path, status, response)
		}
	}
	if checked != 10 {
		t.Errorf("checked %d write routes, want 10; update this test if routes were added or removed", checked)
	}

	env.mustRequest(http.StatusOK, friend, owner, "POST", "/ai/generate-outfit", gin.H{"language": "en"})
}

func TestEditorCanWrite(t *testing.T) {
	env := newTestEnv(t)
	env.share("editor")

	do := func(want int, method, path string, body any) map[string]any {
		t.Helper()
		return env.mustRequest(want, friend, owner, method, path, body)
	}
	created := func(path string, body any) string {
		t.Helper()
		return do(http.StatusCreated, "POST", path, body)["item"].(map[string]any)["ID"].(string)
	}

	category := created("/category", gin.H{"name": "Hats"})
	size := created("/size", gin.H{"name": "48"})
	item := created("/clothing", gin.H{"name": "Beanie", "category_id": category, "size_id": size})

	// The rows must land in the owner's closet, not the editor's.
	var ownerRows int
	if err := env.db.QueryRow(context.Background(), `
		SELECT (SELECT count(*) FROM categories WHERE user_id = $1)
		     + (SELECT count(*) FROM sizes WHERE user_id = $1)
		     + (SELECT count(*) FROM clothing_items WHERE user_id = $1)`, owner).Scan(&ownerRows); err != nil {
		t.Fatal(err)
	}
	if ownerRows != 3 {
		t.Errorf("owner has %d new rows, want 3", ownerRows)
	}

	do(http.StatusOK, "PUT", "/category/"+category, gin.H{"name": "Caps"})
	do(http.StatusOK, "PUT", "/size/"+size, gin.H{"name": "50"})
	do(http.StatusOK, "PUT", "/clothing/"+item, gin.H{"name": "Cap", "category_id": category, "size_id": size})
	do(http.StatusOK, "DELETE", "/clothing/"+item, nil)
	do(http.StatusOK, "DELETE", "/size/"+size, nil)
	do(http.StatusOK, "DELETE", "/category/"+category, nil)

	// Past the role check, image analysis fails on the missing language.
	do(http.StatusBadRequest, "POST", "/ai/analyze-image", nil)
}

func TestAcceptInvitation(t *testing.T) {
	tests := []struct {
		name    string
		userID  string
		prepare func(env *testEnv, id, token string)
		want    int
	}{
		{"valid", friend, nil, http.StatusOK},
		{"accepted again by the same user", friend, func(env *testEnv, _, token string) {
			env.accept(friend, token)
		}, http.StatusOK},
		{"expired", friend, func(env *testEnv, id, _ string) {
			env.exec("UPDATE closet_shares SET expires_at = NOW() - INTERVAL '1 second' WHERE id = $1", id)
		}, http.StatusBadRequest},
		{"revoked", friend, func(env *testEnv, id, _ string) {
			env.mustRequest(http.StatusOK, owner, "", "DELETE", "/closet/shares/"+id, nil)
		}, http.StatusBadRequest},
		{"claimed by another user", friend, func(env *testEnv, _, token string) {
			if status, response := env.accept(stranger, token); status != http.StatusOK {
				env.t.Fatalf("first accept: status %d (%v)", status, response)
			}
		}, http.StatusBadRequest},
		{"own invitation", owner, nil, http.StatusBadRequest},
	}

	env := newTestEnv(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, token := env.invite("viewer")
			if tt.prepare != nil {
				tt.prepare(env, id, token)
			}
			before := shareClaim(env, id)

			status, response := env.accept(tt.userID, token)
			if status != tt.want {
				t.Fatalf("status %d, want %d (%v)", status, tt.want, response)
			}
			after := shareClaim(env, id)
			if tt.want == http.StatusOK && after.String != tt.userID {
				t.Errorf("share belongs to %q, want %q", after.String, tt.userID)
			}
			if tt.want != http.StatusOK && after != before {
				t.Errorf("rejected accept changed the share from %v to %v", before, after)
			}
		})
	}

	if status, _ := env.accept(friend, uuid.NewString()); status != http.StatusBadRequest {
		t.Errorf("unknown token: status %d, want 400", status)
	}
}

func shareClaim(env *testEnv, id string) (userID pgtype.Text) {
	env.t.Helper()
	if err := env.db.QueryRow(context.Background(),
		"SELECT shared_with_user_id FROM closet_shares WHERE id = $1", id).Scan(&userID); err != nil {
		env.t.Fatal(err)
	}
	return userID
}
