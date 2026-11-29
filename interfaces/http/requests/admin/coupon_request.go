package requests

// CouponRequest is the admin create/update coupon form payload.
type CouponRequest struct {
	Code               string `form:"code" binding:"required"`
	Type               string `form:"type" binding:"required"`
	Value              int64  `form:"value"`
	MaxDiscount        int64  `form:"max_discount"`
	MaxUses            int    `form:"max_uses"`
	MaxUsesPerCustomer int    `form:"max_uses_per_customer"`
	FirstOrderOnly     bool   `form:"first_order_only"`
	ScopeType          string `form:"scope_type"`
	StartsAt           string `form:"starts_at"`
	EndsAt             string `form:"ends_at"`
	MinOrderAmount     int64  `form:"min_order_amount"`
	Active             bool   `form:"active"`
}