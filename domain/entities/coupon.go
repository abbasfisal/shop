package entities

import (
	"time"

	"gorm.io/gorm"
)

// Coupon is a discount code. Types:
//   percent        — Value is a percentage (0..100), capped by MaxDiscount
//   fixed          — Value is a fixed amount (Toman) off the order
//   free_shipping  — waives the shipping fee
//
// Scope restricts what the coupon applies to:
//   all | product | category | brand  (see CouponScope rows)
type Coupon struct {
	gorm.Model
	Code               string
	Type               string
	Value              int64
	MaxDiscount        int64
	MaxUses            int
	MaxUsesPerCustomer int
	UsedCount          int
	FirstOrderOnly     bool
	ScopeType          string
	StartsAt           *time.Time
	EndsAt             *time.Time
	MinOrderAmount     int64
	Active             bool

	Scopes []CouponScope `gorm:"foreignKey:CouponID"`
}

// CouponScope links a coupon to a product/category/brand id.
type CouponScope struct {
	gorm.Model
	CouponID  uint
	ScopeType string
	ScopeID   uint
}

// CouponUsage records a successful redemption (for per-customer limits).
type CouponUsage struct {
	gorm.Model
	CouponID       uint
	CustomerID     uint
	OrderID        uint
	DiscountAmount int64
}