package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	dbgenerated "little-closet/db/generated"
	"little-closet/internal/auth"
	"little-closet/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	owner    = "owner-user"
	friend   = "friend-user"
	stranger = "stranger-user"
	demoUser = "demo-user"
)

// testEnv is the real router on a real, freshly migrated database. Only the
// services outside this repo are faked: the auth key server and the AI function.
type testEnv struct {
	t       *testing.T
	db      *pgxpool.Pool
	queries *dbgenerated.Queries
	router  *gin.Engine
	key     ed25519.PrivateKey

	mu      sync.Mutex
	aiCalls []map[string]any
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	pool := newTestDatabase(t)

	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	env := &testEnv{t: t, db: pool, queries: dbgenerated.New(pool), key: private}

	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"keys":[{"kty":"OKP","crv":"Ed25519","alg":"EdDSA","use":"sig","kid":"test","x":%q}]}`,
			base64.RawURLEncoding.EncodeToString(public))
	}))
	t.Cleanup(jwks.Close)

	outfitFunction := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		env.mu.Lock()
		env.aiCalls = append(env.aiCalls, body)
		n := len(env.aiCalls)
		env.mu.Unlock()
		fmt.Fprintf(w, `{"outfit":"outfit %d","weather":{"current":{}}}`, n)
	}))
	t.Cleanup(outfitFunction.Close)

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	verifier, err := auth.NewNeonVerifier(ctx, jwks.URL)
	if err != nil {
		t.Fatal(err)
	}
	env.router = newRouter(config.Config{
		FrontendURL:                   "http://localhost:3000",
		DemoUserID:                    demoUser,
		NeonGenerateOutfitFunctionURL: outfitFunction.URL,
		NeonFunctionSecret:            "secret",
	}, env.queries, verifier)
	return env
}

// newTestDatabase creates a uniquely named database on the TEST_DATABASE_URL
// server, applies every up migration and drops the database afterwards. It
// never touches existing databases and deliberately ignores DATABASE_URL.
func newTestDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	serverURL := os.Getenv("TEST_DATABASE_URL")
	if serverURL == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL must be set in CI")
		}
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	admin, err := pgx.Connect(ctx, serverURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close(ctx) })

	name := "little_closet_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})

	cfg, err := pgxpool.ParseConfig(serverURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	migrations, err := filepath.Glob("../../../migrations/*.up.sql")
	if err != nil || len(migrations) == 0 {
		t.Fatalf("no migrations found (err: %v)", err)
	}
	for _, path := range migrations { // Glob returns sorted paths.
		sql, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(path), err)
		}
	}
	return pool
}

// request calls the API. An empty userID sends no token and an empty closet
// sends no X-Closet-Owner-ID header.
func (e *testEnv) request(userID, closet, method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, reader)
	if userID != "" {
		token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{
			"sub": userID,
			"exp": time.Now().Add(time.Hour).Unix(),
		})
		token.Header["kid"] = "test"
		signed, err := token.SignedString(e.key)
		if err != nil {
			e.t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+signed)
	}
	if closet != "" {
		req.Header.Set("X-Closet-Owner-ID", closet)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)

	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		e.t.Fatalf("%s %s: status %d, body %q: %v", method, path, rec.Code, rec.Body, err)
	}
	return rec.Code, response
}

func (e *testEnv) mustRequest(want int, userID, closet, method, path string, body any) map[string]any {
	e.t.Helper()
	status, response := e.request(userID, closet, method, path, body)
	if status != want {
		e.t.Fatalf("%s %s as %q on closet %q: status %d, want %d (%v)", method, path, userID, closet, status, want, response)
	}
	return response
}

func (e *testEnv) exec(sql string, args ...any) {
	e.t.Helper()
	tag, err := e.db.Exec(context.Background(), sql, args...)
	if err != nil {
		e.t.Fatal(err)
	}
	if tag.RowsAffected() != 1 {
		e.t.Fatalf("%s affected %d rows, want 1", sql, tag.RowsAffected())
	}
}

// invite has owner create an invitation and returns its share ID and token.
func (e *testEnv) invite(role string) (id, token string) {
	e.t.Helper()
	response := e.mustRequest(http.StatusCreated, owner, "", "POST", "/closet/shares", gin.H{"role": role})
	return response["share"].(map[string]any)["id"].(string), response["invite_token"].(string)
}

func (e *testEnv) accept(userID, token string) (int, map[string]any) {
	e.t.Helper()
	return e.request(userID, "", "POST", "/closet/invitations/accept", gin.H{"token": token})
}

// share gives friend access to owner's closet and returns the share ID.
func (e *testEnv) share(role string) string {
	e.t.Helper()
	id, token := e.invite(role)
	if status, response := e.accept(friend, token); status != http.StatusOK {
		e.t.Fatalf("accept invitation: status %d (%v)", status, response)
	}
	return id
}

type wardrobe struct{ categoryID, sizeID, itemID string }

// addWardrobe creates a category, a size and one item in userID's closet.
func (e *testEnv) addWardrobe(userID string) wardrobe {
	e.t.Helper()
	w := wardrobe{uuid.NewString(), uuid.NewString(), uuid.NewString()}
	e.exec("INSERT INTO categories (id, user_id, name) VALUES ($1, $2, 'Bodysuits')", w.categoryID, userID)
	e.exec("INSERT INTO sizes (id, user_id, name) VALUES ($1, $2, '62')", w.sizeID, userID)
	e.addItem(userID, w, w.itemID, "Striped bodysuit")
	return w
}

func (e *testEnv) addItem(userID string, w wardrobe, id, name string) {
	e.t.Helper()
	e.exec("INSERT INTO clothing_items (id, user_id, name, category_id, size_id) VALUES ($1, $2, $3, $4, $5)",
		id, userID, name, w.categoryID, w.sizeID)
}
