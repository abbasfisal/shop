package home

import (
	"context"
	"shop/application/dto/admin"
	CustomerResp "shop/application/dto/web"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/infrastructure/payment/zarinpal"
	"shop/interfaces/http/requests/web"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type HomeServiceInterface interface {
	GetProducts(ctx context.Context, limit int) (*responses.Products, domain_err.CustomError)
	GetCategories(ctx context.Context, limit int) (*responses.Categories, domain_err.CustomError)
	ShowCategory(ctx context.Context, columnName string, value any) (*responses.Category, domain_err.CustomError)

	ListProductByCategorySlug(c *gin.Context, slug string) (pagination.Pagination, error)

	// SearchProducts is the free-text storefront search behind GET /search?q=....
	SearchProducts(c *gin.Context, query string) (pagination.Pagination, error)

	// GetMenu fetch categories to show in menu
	GetMenu(c context.Context) ([]*CustomerResp.CategoryResponse, error)
	SendOtp(ctx context.Context, Mobile string) (*entities.OTP, domain_err.CustomError)
	VerifyOtp(c *gin.Context, mobile string, req *requests.CustomerVerifyRequest) domain_err.CustomError
	ProcessCustomerAuthentication(c *gin.Context, mobile string) (CustomerResp.CustomerSession, domain_err.CustomError)
	LogOut(c *gin.Context) bool
	UpdateProfile(c *gin.Context, req *requests.CustomerProfileRequest) domain_err.CustomError
	GetSingleProduct(c *gin.Context, productSku string, productSlug string) (map[string]interface{}, []entities.RecommendedProduct, domain_err.CustomError)

	//------cart

	AddToCart(c *gin.Context, productID uint, req requests.AddToCartRequest)
	// AddToCartForCustomer replays an add-to-cart posted while logged out.
	AddToCartForCustomer(c *gin.Context, productID uint, req requests.AddToCartRequest) bool
	CartItemIncrement(c *gin.Context, req *requests.IncreaseCartItemQty) error
	CartItemDecrement(c *gin.Context, req *requests.IncreaseCartItemQty) bool
	RemoveCartItem(c *gin.Context, req *requests.IncreaseCartItemQty) bool
	// StoreAddress persists a new address and returns its id (0 on failure).
	StoreAddress(c *gin.Context, req *requests.StoreAddressRequest) uint

	// ProcessOrderPayment convert cart to order and remove cart. addressID is
	// the checkout-selected address (0 = the customer's primary address).
	ProcessOrderPayment(c *gin.Context, zarin *zarinpal.Zarinpal, addressID uint) (*entities.Order, *entities.Payment, uint, error)

	VerifyPayment(c *gin.Context, payment *entities.Order, refID string, verified bool)
	GetPaymentBy(c *gin.Context, authority string) (*entities.Order, entities.Customer, error)

	ListOrders(c *gin.Context) (pagination.Pagination, error)
	GetOrderBy(c *gin.Context, orderNumber string) (interface{}, interface{})

	// GetHomeFeed returns everything the new storefront home renders: the
	// product rails, the category showcase, the brand strip and the banners
	// grouped by their homepage slot.
	GetHomeFeed(ctx context.Context) (*HomeFeed, domain_err.CustomError)
}
