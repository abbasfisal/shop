-- +goose Up
-- ============================================================
-- The user-panel tables were created with only created_at (and a
-- few with deleted_at), but the Go entities embed gorm.Model which
-- also expects updated_at (and deleted_at for soft deletes). Without
-- these columns every INSERT/UPDATE failed with:
--   ERROR: column "updated_at" of relation "coupons" does not exist
-- This aligns the schema with gorm.Model for all user-panel tables.
-- ============================================================

ALTER TABLE coupons        ADD COLUMN updated_at TIMESTAMPTZ;
ALTER TABLE coupon_scopes  ADD COLUMN updated_at TIMESTAMPTZ;
ALTER TABLE coupon_scopes  ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE coupon_usages  ADD COLUMN updated_at TIMESTAMPTZ;
ALTER TABLE coupon_usages  ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE wishlists      ADD COLUMN updated_at TIMESTAMPTZ;
ALTER TABLE wishlists      ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE reviews        ADD COLUMN updated_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE reviews        DROP COLUMN IF EXISTS updated_at;
ALTER TABLE wishlists      DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE wishlists      DROP COLUMN IF EXISTS updated_at;
ALTER TABLE coupon_usages  DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE coupon_usages  DROP COLUMN IF EXISTS updated_at;
ALTER TABLE coupon_scopes  DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE coupon_scopes  DROP COLUMN IF EXISTS updated_at;
ALTER TABLE coupons        DROP COLUMN IF EXISTS updated_at;