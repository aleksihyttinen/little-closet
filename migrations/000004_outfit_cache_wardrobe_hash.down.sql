DELETE FROM outfit_generation_cache;

ALTER TABLE outfit_generation_cache
    DROP COLUMN wardrobe_hash,
    ADD COLUMN wardrobe_updated_at TIMESTAMPTZ NOT NULL;
