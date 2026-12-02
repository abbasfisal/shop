-- +goose Up
-- ============================================================
-- settings: generic key/value store for global storefront toggles.
-- Seeded with the «نمایش استوری‌ها» switch (stories_enabled).
-- ============================================================

CREATE TABLE settings (
    key         VARCHAR(100) PRIMARY KEY,
    value       TEXT NOT NULL DEFAULT '',
    updated_at  TIMESTAMPTZ DEFAULT now()
);

INSERT INTO settings (key, value) VALUES ('stories_enabled', '1');

COMMENT ON TABLE settings IS 'global key/value settings (storefront toggles)';

-- +goose Down
DROP TABLE IF EXISTS settings;