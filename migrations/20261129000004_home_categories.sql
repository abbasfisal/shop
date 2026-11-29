-- +goose Up
-- ============================================================
-- Curated homepage category circles («خرید بر اساس دسته‌بندی»).
-- The admin picks which categories appear (and their order); when the
-- table is empty the homepage falls back to active categories that
-- have an image.
-- ============================================================

CREATE TABLE home_categories (
    id          BIGSERIAL PRIMARY KEY,
    category_id BIGINT NOT NULL UNIQUE REFERENCES categories(id) ON DELETE CASCADE,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX idx_home_categories_sort ON home_categories (sort_order, id);

-- +goose Down
DROP TABLE IF EXISTS home_categories;