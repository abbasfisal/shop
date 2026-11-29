-- +goose Up
-- ============================================================
-- Enable/disable (soft status) for attributes and their values.
-- Existing rows are active by default so nothing disappears from
-- the storefront after the migration.
-- ============================================================

ALTER TABLE attributes ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE attribute_values ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE;

CREATE INDEX idx_attributes_is_active ON attributes (is_active);
CREATE INDEX idx_attribute_values_is_active ON attribute_values (is_active);

-- +goose Down
DROP INDEX IF EXISTS idx_attribute_values_is_active;
DROP INDEX IF EXISTS idx_attributes_is_active;
ALTER TABLE attribute_values DROP COLUMN IF EXISTS is_active;
ALTER TABLE attributes DROP COLUMN IF EXISTS is_active;