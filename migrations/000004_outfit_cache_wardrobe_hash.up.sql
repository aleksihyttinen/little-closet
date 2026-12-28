DELETE FROM outfit_generation_cache;

ALTER TABLE outfit_generation_cache
    DROP COLUMN wardrobe_updated_at,
    ADD COLUMN wardrobe_hash TEXT NOT NULL;
