package repositories

import (
	"context"
	"shop/application/dto/web"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/interfaces/http/requests/web"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type HomeRepositoryInterface interface {
	GetRandomProducts(ctx context.Context, limit int) ([]*entities.Product, error)
	GetLatestProducts(ctx context.Context, limit int) ([]*entities.Product, error)
	GetCategories(ctx context.Context, limit int) ([]*entities.Category, error)
	GetProduct(c *gin.Context, productSku, productSlug string) (map[string]interface{}, []entities.RecommendedProduct, error)
	GetProductByID(c *gin.Context, productID uint) (*entities.Product, error)
	GetProductsBy(ctx context.Context, columnName string, value any) ([]*entities.Product, error)
	GetCategoryBy(ctx context.Context, columnName string, value any) (*entities.Category, error)
	NewOtp(ctx context.Context, mobile string) (*entities.OTP, domain_err.CustomError)
	VerifyOtp(c *gin.Context, mobile string, req *requests.CustomerVerifyRequest) (*entities.OTP, error)
	ProcessCustomerAuthenticate(c *gin.Context, mobile string) (entities.Session, error)
	LogOut(c *gin.Context) error
	UpdateProfile(c *gin.Context, req *requests.CustomerProfileRequest) error
	GetMenu(ctx context.Context) ([]*entities.Category, error)
	ListProductBy(c *gin.Context, slug string) (pagination.Pagination, error)
	// SearchProducts is the free-text storefront search behind GET /search?q=...
	// (title / sku / slug ILIKE, published only, paginated like ListProductBy).
	SearchProducts(c *gin.Context, query string) (pagination.Pagination, error)
	InsertCart(c *gin.Context, user responses.Customer, product *entities.Product, req requests.AddToCartRequest)
	// ResolveCartInventory validates the variant the customer picked for a
	// product (stock-only products accept 0) and returns the id to store.
	ResolveCartInventory(c *gin.Context, productID, inventoryID uint) (uint, error)
	IncreaseCartItemCount(c *gin.Context, req *requests.IncreaseCartItemQty) error
	DecreaseCartItemCount(c *gin.Context, req *requests.IncreaseCartItemQty) error
	DeleteCartItem(c *gin.Context, req *requests.IncreaseCartItemQty) error
	CreateOrUpdateAddress(c *gin.Context, req *requests.StoreAddressRequest) (uint, error)
	// GenerateOrderFromCart create new order and new order-item from cart and cart-item then remove cart.
	// addressID is the checkout-selected address (0 = the customer's primary address).
	GenerateOrderFromCart(c *gin.Context, discount uint, couponID uint, couponCode string, freeShipping bool, addressID uint) (orderModel *entities.Order, inventoryID uint, GenerateOrderErr error)

	OrderPaidSuccessfully(c *gin.Context, order *entities.Order, refID string, verified bool) (*entities.Order, bool, domain_err.CustomError)
	CreatePayment(c *gin.Context, payment *entities.Payment) error
	GetPayment(c *gin.Context, authority string) (*entities.Order, entities.Customer, error)
	GetPaginatedOrders(c *gin.Context) (pagination.Pagination, error)
	GetOrder(c *gin.Context, orderNumber string) (*entities.Order, error)

	// ---- storefront home feed (new Home6 design) ----
	// GetHomeProducts returns the newest published products for the home rails.
	GetHomeProducts(ctx context.Context, limit int) ([]*entities.Product, error)
	// GetHomeDiscountedProducts returns published products that carry a real
	// discount (effective price below the crossed-out sale base).
	GetHomeDiscountedProducts(ctx context.Context, limit int) ([]*entities.Product, error)
	// GetHomeBestSellingProducts returns published products ordered by sold
	// quantity (order_items), falling back to the newest products when there
	// are no sales yet.
	GetHomeBestSellingProducts(ctx context.Context, limit int) ([]*entities.Product, error)
	// GetHomeCategories returns active categories with an image for the
	// category circles.
	GetHomeCategories(ctx context.Context, limit int) ([]*entities.Category, error)
	// GetHomeBrands returns brands that own at least one published product.
	GetHomeBrands(ctx context.Context, limit int) ([]*entities.Brand, error)
}
