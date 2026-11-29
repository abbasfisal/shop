package entities

import (
	"time"

	"gorm.io/gorm"
)

// Wishlist is a customer's saved-for-later product.
type Wishlist struct {
	gorm.Model
	CustomerID uint `gorm:"index:idx_wishlists_customer"`
	ProductID  uint
}

// Review is a customer rating/comment on a product.
type Review struct {
	gorm.Model
	ProductID  uint
	CustomerID uint
	Rating     int
	Comment    string
	Status     string
}

// Coupon is a discount code applied at checkout.
type Coupon struct {
	gorm.Model
	Code           string
	Type           string // percent | fixed
	Value          int64
	MaxUses        int
	UsedCount      int
	StartsAt       *time.Time
	EndsAt         *time.Time
	MinOrderAmount int64
	Active         bool
}