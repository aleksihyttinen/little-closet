package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (e *testEnv) wardrobeHash(userID string) string {
	e.t.Helper()
	hash, err := e.queries.GetWardrobeHash(context.Background(), userID)
	if err != nil {
		e.t.Fatal(err)
	}
	return hash
}

func TestWardrobeChangesMissOutfitCache(t *testing.T) {
	tests := []struct {
		name   string
		change func(env *testEnv, w wardrobe)
	}{
		{"item deleted", func(env *testEnv, w wardrobe) {
			env.mustRequest(http.StatusOK, owner, "", "DELETE", "/clothing/"+w.itemID, nil)
		}},
		{"category renamed", func(env *testEnv, w wardrobe) {
			env.mustRequest(http.StatusOK, owner, "", "PUT", "/category/"+w.categoryID, gin.H{"name": "Onesies"})
		}},
		{"size renamed", func(env *testEnv, w wardrobe) {
			env.mustRequest(http.StatusOK, owner, "", "PUT", "/size/"+w.sizeID, gin.H{"name": "68"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv(t)
			w := env.addWardrobe(owner)
			// Added last, so deleting the first item leaves MAX(updated_at) as is.
			env.addItem(owner, w, uuid.NewString(), "Wool socks")

			env.assertOutfit(false)
			env.assertOutfit(true)
			before := env.wardrobeHash(owner)
			tt.change(env, w)
			if env.wardrobeHash(owner) == before {
				t.Error("wardrobe hash did not change")
			}
			env.assertOutfit(false)
			env.assertOutfit(true)
		})
	}
}

// assertOutfit requests an outfit as owner and checks whether it was cached.
func (e *testEnv) assertOutfit(wantCached bool) {
	e.t.Helper()
	response := e.mustRequest(http.StatusOK, owner, "", "POST", "/ai/generate-outfit",
		gin.H{"latitude": 60.17, "longitude": 24.94, "language": "en"})
	if response["cached"] != wantCached {
		e.t.Errorf("cached = %v, want %v", response["cached"], wantCached)
	}
}

func TestOutfitCacheExpiresAfterAnHour(t *testing.T) {
	env := newTestEnv(t)
	env.assertOutfit(false) // Also covers an empty wardrobe.
	env.exec("UPDATE outfit_generation_cache SET created_at = NOW() - INTERVAL '59 minutes'")
	env.assertOutfit(true)
	env.exec("UPDATE outfit_generation_cache SET created_at = NOW() - INTERVAL '61 minutes'")
	env.assertOutfit(false)
}

func TestWardrobeHashEncoding(t *testing.T) {
	env := newTestEnv(t)

	// The same item with text moved between fields must not hash the same.
	id := uuid.NewString()
	seen := map[string]string{env.wardrobeHash(owner): "empty wardrobe"}
	for _, names := range [][3]string{
		{"a", "b", "c"},
		{"a, b", "c", "d"},
		{"a", "b, c", "d"},
		{`a", "b`, "c", "d"},
		{"ab", "c", "d"},
		{"a", "bc", "d"},
	} {
		categoryID, sizeID := uuid.NewString(), uuid.NewString()
		env.exec("INSERT INTO categories (id, user_id, name) VALUES ($1, $2, $3)", categoryID, owner, names[1])
		env.exec("INSERT INTO sizes (id, user_id, name) VALUES ($1, $2, $3) ON CONFLICT (user_id, name) DO UPDATE SET id = EXCLUDED.id",
			sizeID, owner, names[2])
		env.exec("INSERT INTO clothing_items (id, user_id, name, category_id, size_id) VALUES ($1, $2, $3, $4, $5)",
			id, owner, names[0], categoryID, sizeID)

		hash := env.wardrobeHash(owner)
		if previous, ok := seen[hash]; ok {
			t.Errorf("%q hashes the same as %s", names, previous)
		}
		seen[hash] = names[0] + "|" + names[1] + "|" + names[2]

		env.exec("DELETE FROM clothing_items WHERE id = $1", id)
		env.exec("DELETE FROM categories WHERE id = $1", categoryID)
	}
}

func TestDemoOutfitIgnoresClientCoordinates(t *testing.T) {
	env := newTestEnv(t)
	env.addWardrobe(demoUser)

	for i, body := range []gin.H{
		{"language": "en"},
		{"language": "en", "latitude": 10, "longitude": 20},
		{"language": "en", "latitude": "not a number", "longitude": -99.5},
	} {
		response := env.mustRequest(http.StatusOK, "", "", "POST", "/demo/ai/generate-outfit", body)
		if response["cached"] != (i > 0) {
			t.Errorf("request %d: cached = %v", i, response["cached"])
		}
	}
	env.mustRequest(http.StatusOK, "", "", "POST", "/demo/ai/generate-outfit", gin.H{"language": "fi"})
	env.mustRequest(http.StatusBadRequest, "", "", "POST", "/demo/ai/generate-outfit", gin.H{"language": "sv"})

	if len(env.aiCalls) != 2 {
		t.Fatalf("made %d AI calls, want one per language", len(env.aiCalls))
	}
	for _, call := range env.aiCalls {
		if call["latitude"] != 61.5 || call["longitude"] != 23.8 || call["user_id"] != demoUser {
			t.Errorf("AI call = %v, want Tampere for the demo user", call)
		}
	}

	// Signed-in requests still use the client's rounded coordinates.
	env.assertOutfit(false)
	if call := env.aiCalls[2]; call["latitude"] != 60.2 || call["longitude"] != 24.9 {
		t.Errorf("signed-in AI call = %v, want 60.2, 24.9", call)
	}
}
