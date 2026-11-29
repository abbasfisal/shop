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
	DeleteAddress(c *gin.Context, customerID, addressID uint) error

	// coupons
	FindCoupon(c *gin.Context, code string) (*entities.Coupon, error)
	IncrementCouponUse(c *gin.Context, id uint) error

	// orders
	GetOrder(c *gin.Context, customerID, orderID uint) (*entities.Order, error)
	UpdateOrderStatus(c *gin.Context, customerID, orderID uint, status uint) error
}