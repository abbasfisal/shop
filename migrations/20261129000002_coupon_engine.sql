-- +goose Up
-- ============================================================
-- Comprehensive coupon engine:
--   types: percent | fixed | free_shipping
--   rules: min order, max discount, usage limits, per-customer limit,
--          first-order-only, validity window, scope (all/product/category/brand)
-- ============================================================

ALTER TABLE coupons DROP CONSTRAINT IF EXISTS coupons_type_check;
ALTER TABLE coupons ALTER COLUMN type SET DEFAULT 'percent';
ALTER TABLE coupons ADD COLUMN max_discount            BIGINT  NOT NULL DEFAULT 0;
ALTER TABLE coupons ADD COLUMN max_uses_per_customer   INTEGER NOT NULL DEFAULT 0;
ALTER TABLE coupons ADD COLUMN first_order_only        BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE coupons ADD COLUMN scope_type              VARCHAR(16) NOT NULL DEFAULT 'all';
ALTER TABLE coupons ADD CONSTRAINT coupons_type_check  CHECK (type IN ('percent','fixed','free_shipping'));
ALTER TABLE coupons ADD CONSTRAINT coupons_scope_check CHECK (scope_type IN ('all','product','category','brand'));

CREATE TABLE coupon_scopes (
    id          BIGSERIAL PRIMARY KEY,
    coupon_id   BIGINT NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    scope_type  VARCHAR(16) NOT NULL,
    scope_id    BIGINT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_coupon_scopes_coupon ON coupon_scopes (coupon_id);

CREATE TABLE coupon_usages (
    id              BIGSERIAL PRIMARY KEY,
    coupon_id       BIGINT NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    customer_id     BIGINT NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    order_id        BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_coupon_usages_coupon_customer ON coupon_usages (coupon_id, customer_id);

ALTER TABLE orders ADD COLUMN coupon_id   BIGINT REFERENCES coupons(id) ON DELETE SET NULL;
ALTER TABLE orders ADD COLUMN coupon_code VARCHAR(50);

-- +goose Down
ALTER TABLE orders DROP COLUMN IF EXISTS coupon_code;
ALTER TABLE orders DROP COLUMN IF EXISTS coupon_id;
DROP TABLE IF EXISTS coupon_usages;
DROP TABLE IF EXISTS coupon_scopes;
ALTER TABLE coupons DROP CONSTRAINT IF EXISTS coupons_scope_check;
ALTER TABLE coupons DROP CONSTRAINT IF EXISTS coupons_type_check;
ALTER TABLE coupons DROP COLUMN IF EXISTS scope_type;
ALTER TABLE coupons DROP COLUMN IF EXISTS first_order_only;
ALTER TABLE coupons DROP COLUMN IF EXISTS max_uses_per_customer;
ALTER TABLE coupons DROP COLUMN IF EXISTS max_discount;
ALTER TABLE coupons ADD CONSTRAINT coupons_type_check CHECK (type IN ('percent','fixed'));