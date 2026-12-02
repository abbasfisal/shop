-- +goose Up
-- ============================================================
-- stories: managed «استوری» circles shown at the top of the storefront
-- home. Each story links one product (image + title are taken from the
-- product) with an optional Aparat/YouTube video, an optional display
-- window [starts_at, ends_at] and an active flag. Ordered by sort_order.
-- ============================================================

CREATE TABLE stories (
    id          BIGSERIAL PRIMARY KEY,
    -- optional custom title; empty → the product title is used
    title       VARCHAR(255) NOT NULL DEFAULT '',
    video_url   TEXT NOT NULL,
    product_id  BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    starts_at   DATE,
    ends_at     DATE,
    status      BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_stories_active ON stories (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_stories_deleted_at ON stories (deleted_at);
CREATE INDEX idx_stories_product ON stories (product_id);

COMMENT ON COLUMN stories.title IS 'عنوان اختیاری؛ خالی یعنی عنوان محصول';
COMMENT ON COLUMN stories.video_url IS 'لینک ویدیو (مثلاً اپارات یا یوتیوب)';

-- +goose Down
DROP TABLE IF EXISTS stories;