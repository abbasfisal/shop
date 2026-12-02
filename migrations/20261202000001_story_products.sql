-- +goose Up
-- ============================================================
-- stories can now link SEVERAL products (many-to-many).
-- Existing single product_id values are migrated into the join
-- table before the old column is dropped.
-- ============================================================

CREATE TABLE story_products (
    id          BIGSERIAL PRIMARY KEY,
    story_id    BIGINT NOT NULL REFERENCES stories (id) ON DELETE CASCADE,
    product_id  BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX idx_story_products_story ON story_products (story_id);
CREATE INDEX idx_story_products_product ON story_products (product_id);

-- migrate the existing one-product-per-story data
INSERT INTO story_products (story_id, product_id, sort_order)
SELECT id, product_id, 0 FROM stories WHERE product_id IS NOT NULL;

ALTER TABLE stories DROP COLUMN product_id;

COMMENT ON TABLE story_products IS 'products attached to a story (draggable rail)';

-- +goose Down
ALTER TABLE stories ADD COLUMN product_id BIGINT;
UPDATE stories s
SET product_id = (
    SELECT sp.product_id FROM story_products sp
    WHERE sp.story_id = s.id ORDER BY sp.sort_order ASC, sp.id ASC LIMIT 1
);
DROP TABLE IF EXISTS story_products;