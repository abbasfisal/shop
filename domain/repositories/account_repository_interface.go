package repositories

import (
	"shop/domain/entities"

	"github.com/gin-gonic/gin"
)

type AccountRepositoryInterface interface {
	// wishlist
	AddWishlist(c *gin.Context, customerID, productID uint) error
	RemoveWishlist(c *gin.Context, customerID, productID uint) error
	ListWishlist(c *gin.Context, customerID uint) ([]entities.Wishlist, error)
	ListWishlistProducts(c *gin.Context, customerID uint) ([]entities.Product, error)
	IsWishlisted(c *gin.Context, customerID, productID uint) bool

	// reviews
	CreateReview(c *gin.Context, review *entities.Review) error
	ListApprovedReviews(c *gin.Context, productID uint) ([]entities.Review, error)
	ReviewSummary(c *gin.Context, productID uint) (count int, avg float64)

	// addresses
	ListAddresses(c *gin.Context, customerID uint) ([]entities.Address, error)
	FindAddress(c *gin.Context, customerID, addressID uint) (*entities.Address, error)
	DeleteAddress(c *gin.Context, customerID, addressID uint) error
	UpdateAddress(c *gin.Context, customerID, addressID uint, receiverName, receiverMobile, receiverAddress, receiverPostalCode string) error

	// orders
	GetOrder(c *gin.Context, customerID, orderID uint) (*entities.Order, error)
	UpdateOrderStatus(c *gin.Context, customerID, orderID uint, status uint) error
	ListReturnedOrders(c *gin.Context, customerID uint) ([]*entities.Order, error)

	// coupons — admin CRUD
	ListCoupons(c *gin.Context) ([]entities.Coupon, error)
	FindCouponByID(c *gin.Context, id uint) (*entities.Coupon, error)
	CreateCoupon(c *gin.Context, coupon *entities.Coupon, scopes []entities.CouponScope) error
	UpdateCoupon(c *gin.Context, coupon *entities.Coupon, scopes []entities.CouponScope) error
	DeleteCoupon(c *gin.Context, id uint) error
	SetCouponActive(c *gin.Context, id uint, active bool) error

	// coupons — validation
	FindCoupon(c *gin.Context, code string) (*entities.Coupon, error)
	CountCustomerOrders(c *gin.Context, customerID uint) int
	CountCustomerCouponUsage(c *gin.Context, couponID, customerID uint) int
	CouponCovers(c *gin.Context, coupon *entities.Coupon, productIDs []uint) bool
	RecordCouponUsage(c *gin.Context, couponID, customerID, orderID uint, amount int64) error
	IncrementCouponUse(c *gin.Context, id uint) error

	// profile summary (new profile dashboard)
	// CountOrdersByStatus counts the customer's orders whose status is in the
	// given set (empty set = every order).
	CountOrdersByStatus(c *gin.Context, customerID uint, statuses []uint, out *int64)
	// ListCustomerReviews returns every review the customer wrote.
	ListCustomerReviews(c *gin.Context, customerID uint) ([]*entities.Review, error)
	// FrequentProducts returns the products this customer ordered the most.
	FrequentProducts(c *gin.Context, customerID uint, limit int) ([]*entities.Product, error)
	// RecentProducts returns the products of the customer's latest orders.
	RecentProducts(c *gin.Context, customerID uint, limit int) ([]*entities.Product, error)
}
