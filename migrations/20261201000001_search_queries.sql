-- +goose Up
-- ============================================================
-- Storefront search log («کلمات جستجوی کاربران»).
-- Every free-text query typed in the header search box (and the
-- live Typesense autocomplete) is recorded here so the admin
-- dashboard can report the most-searched terms.
-- ============================================================

CREATE TABLE search_queries (
    id          BIGSERIAL PRIMARY KEY,
    term        TEXT NOT NULL,
    customer_id BIGINT NULL REFERENCES customers(id) ON DELETE SET NULL,
    source      VARCHAR(20) NOT NULL DEFAULT 'web',   -- web | typesense
    result_count INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_search_queries_term ON search_queries (term);
CREATE INDEX idx_search_queries_created ON search_queries (created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS search_queries;