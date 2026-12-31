-- name: GetCachedOutfit :one
SELECT
    outfit,
    weather,
    created_at,
    wardrobe_hash
FROM outfit_generation_cache
WHERE user_id = $5
  AND latitude = $1
  AND longitude = $2
  AND language = $3
  AND wardrobe_hash = $4
  AND created_at > NOW() - INTERVAL '1 hour'
LIMIT 1;


-- name: UpsertCachedOutfit :one
INSERT INTO outfit_generation_cache (
    user_id,
    latitude,
    longitude,
    language,
    wardrobe_hash,
    outfit,
    weather
)
VALUES ($7, $1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, latitude, longitude, language)
DO UPDATE SET
    wardrobe_hash = EXCLUDED.wardrobe_hash,
    outfit = EXCLUDED.outfit,
    weather = EXCLUDED.weather,
    created_at = NOW()
RETURNING
    id,
    user_id,
    latitude,
    longitude,
    language,
    outfit,
    weather,
    created_at,
    wardrobe_hash;


-- name: GetWardrobeHash :one
-- Covers everything the outfit prompt uses. JSON keeps field boundaries
-- unambiguous, and an empty wardrobe hashes as [].
SELECT encode(sha256(convert_to(
    COALESCE(
        jsonb_agg(jsonb_build_array(ci.id, ci.name, c.name, s.name) ORDER BY ci.id),
        '[]'::jsonb
    )::text,
    'UTF8'
)), 'hex')::text AS wardrobe_hash
FROM clothing_items ci
JOIN categories c ON c.id = ci.category_id
JOIN sizes s ON s.id = ci.size_id
WHERE ci.user_id = $1;
