package home

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"shop/application/dto/admin"
	CustomerRes "shop/application/dto/web"
	"shop/application/usecases/account"
	"shop/application/usecases/setting"
	"shop/application/usecases/story"
	"shop/bootstrap"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/infrastructure/events"
	"shop/infrastructure/messages"
	"shop/infrastructure/payment/zarinpal"
	"shop/interfaces/http/requests/web"
	"shop/pkg/cache"
	"shop/pkg/helpers"
	"shop/pkg/pagination"
	"shop/pkg/sessions"
	"shop/pkg/util"
	"time"

	"github.com/gin-gonic/gin"
)

type HomeService struct {
	dep        *bootstrap.Dependencies
	repo       repositories.HomeRepositoryInterface
	accountSrv *account.AccountService
	storySrv   *story.StoryService
	settingSrv *setting.SettingService
}

func NewHomeService(dep *bootstrap.Dependencies, repo repositories.HomeRepositoryInterface, accountSrv *account.AccountService, eventManager *events.EventManager, storySrv *story.StoryService, settingSrv *setting.SettingService) HomeServiceInterface {

	return &HomeService{
		dep:        dep,
		repo:       repo,
		accountSrv: accountSrv,
		storySrv:   storySrv,
		settingSrv: settingSrv,
	}
}

//-----------------------------------
//<<<<<<<<<<<< Method >>>>>>>>>>>>>>>
//-----------------------------------

func (h *HomeService) GetProducts(ctx context.Context, limit int) (*responses.Products, domain_err.CustomError) {

	products, err := h.repo.GetLatestProducts(ctx, limit)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return responses.ToProducts(products), domain_err.CustomError{}
}

func (h *HomeService) GetCategories(ctx context.Context, limit int) (*responses.Categories, domain_err.CustomError) {

	categories, err := h.repo.GetCategories(ctx, limit)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return responses.ToCategories(categories), domain_err.CustomError{}
}

func (h *HomeService) ListProductByCategorySlug(c *gin.Context, slug string) (pagination.Pagination, error) {

	productList, err := h.repo.ListProductBy(c, slug)
	if err != nil {
		return pagination.Pagination{}, err
	}

	return productList, nil

}

// SearchProducts is the free-text storefront search behind GET /search?q=....
func (h *HomeService) SearchProducts(c *gin.Context, query string) (pagination.Pagination, error) {

	productList, err := h.repo.SearchProducts(c, query)
	if err != nil {
		return pagination.Pagination{}, err
	}

	return productList, nil

}

func (h *HomeService) ShowCategory(ctx context.Context, columnName string, value any) (*responses.Category, domain_err.CustomError) {

	category, err := h.repo.GetCategoryBy(ctx, columnName, value)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return responses.ToCategory(category), domain_err.CustomError{}
}

func (h *HomeService) SendOtp(ctx context.Context, Mobile string) (*entities.OTP, domain_err.CustomError) {
	return h.repo.NewOtp(ctx, Mobile)
}

func (h *HomeService) VerifyOtp(c *gin.Context, mobile string, req *requests.CustomerVerifyRequest) domain_err.CustomError {
	otp, err := h.repo.VerifyOtp(c, mobile, req)

	if err != nil {
		return domain_err.HandleError(err, custom_messages.OTPIsNotValid)
	}

	fmt.Println("--- home_service:VerifyOtp ---  otp is :--- ", otp)
	return domain_err.CustomError{}
}

func (h *HomeService) ProcessCustomerAuthentication(c *gin.Context, mobile string) (CustomerRes.CustomerSession, domain_err.CustomError) {
	sess, err := h.repo.ProcessCustomerAuthenticate(c, mobile)
	if err != nil {
		fmt.Println("------ error ProcessCustomerAuthentication: line : 99 ", err)
		return CustomerRes.CustomerSession{}, domain_err.New(err.Error(), "مشکل در ایجاد سشن", domain_err.CreateSessionFailedCode)
	}

	return CustomerRes.ToCustomerSession(sess), domain_err.CustomError{}
}

func (h *HomeService) LogOut(c *gin.Context) bool {
	err := h.repo.LogOut(c)
	if err != nil {
		return false
	}

	sessions.ClearAll(c)
	return true
}

func (h *HomeService) UpdateProfile(c *gin.Context, req *requests.CustomerProfileRequest) domain_err.CustomError {
	if err := h.repo.UpdateProfile(c, req); err != nil {
		fmt.Println("--- update profile failed : --- ", err)
		return domain_err.New(err.Error(), domain_err.SomethingWrongHappened, 500)
	}
	return domain_err.CustomError{}
}

// menuCacheTTL keeps the header menu fresh even when a category row is
// written outside the repository (e.g. by the seeder, which cannot invalidate
// the cache). Category writes still invalidate it immediately.
const menuCacheTTL = 5 * time.Minute

func (h *HomeService) GetMenu(c context.Context) ([]*CustomerRes.CategoryResponse, error) {
	if menu, ok := menuFromCache(c); ok {
		return menu, nil
	}

	// cache miss / stale entry → read the categories from the database
	menu, err := h.repo.GetMenu(c)
	if err != nil {
		return nil, err
	}

	categoryResponses := make([]*CustomerRes.CategoryResponse, 0, len(menu))
	for _, category := range menu {
		categoryResponses = append(categoryResponses, CustomerRes.ToMenuResponse(category))
	}

	// never cache an empty menu: json.Marshal(nil slice) is the literal
	// "null", and with a no-expiry key that value poisoned the menu forever
	// (the header showed an empty «دسته بندی کالاها» panel).
	if len(categoryResponses) > 0 {
		payload, marshalErr := json.Marshal(categoryResponses)
		if marshalErr != nil {
			fmt.Println("---- menu marshal error :", marshalErr)
		} else if setErr := cache.Set(c, "menu", string(payload), menuCacheTTL); setErr != nil {
			fmt.Println("---- cache set menu key error: ", setErr)
		}
	}
	return categoryResponses, nil
}

// menuFromCache returns the cached menu only when it is a usable payload.
// "null" / "[]" / unparsable / empty entries are treated as a miss so the
// next request rebuilds them from the database.
func menuFromCache(c context.Context) ([]*CustomerRes.CategoryResponse, bool) {
	raw := cache.Get(c, "menu")
	if raw == "" || raw == "null" || raw == "[]" {
		return nil, false
	}

	var menu []*CustomerRes.CategoryResponse
	if err := json.Unmarshal([]byte(raw), &menu); err != nil || len(menu) == 0 {
		return nil, false
	}
	return menu, true
}

func (h *HomeService) GetSingleProduct(c *gin.Context, productSku string, productSlug string) (map[string]interface{}, []entities.RecommendedProduct, domain_err.CustomError) {

	product, recommendations, err := h.repo.GetProduct(c, productSku, productSlug)
	if err != nil {
		return nil, nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}

	return product, recommendations, domain_err.CustomError{}
}

func (h *HomeService) AddToCart(c *gin.Context, productID uint, req requests.AddToCartRequest) {
	prod, err := h.repo.GetProductByID(c, productID)
	if err != nil {
		fmt.Println("[error]-[AddToCart]: product not found, id:", productID)
		return
	}

	//store in cart
	user, ok := helpers.GetAuthUser(c)
	if !ok || user.ID <= 0 {
		return
	}

	h.insertCartItem(c, user, prod, productID, req)

	fmt.Println("succ find :title", prod.Title)
}

// AddToCartForCustomer replays an add-to-cart posted while logged out. On the
// OTP response the `auth` context key does not exist yet, so the customer is
// resolved from the session that was just created.
func (h *HomeService) AddToCartForCustomer(c *gin.Context, productID uint, req requests.AddToCartRequest) bool {
	prod, err := h.repo.GetProductByID(c, productID)
	if err != nil {
		fmt.Println("[error]-[AddToCartForCustomer]: product not found, id:", productID)
		return false
	}

	user := helpers.CustomerAuth(c)
	if user.ID <= 0 {
		return false
	}

	return h.insertCartItem(c, user, prod, productID, req)
}

// insertCartItem resolves the picked variant (and reports a flash message
// when the selection is unusable) before the line lands in the cart.
func (h *HomeService) insertCartItem(c *gin.Context, user CustomerRes.Customer, prod *entities.Product, productID uint, req requests.AddToCartRequest) bool {
	inventoryID, invErr := h.repo.ResolveCartInventory(c, productID, req.InventoryID)
	if invErr != nil {
		fmt.Println("[error]-[insertCartItem]: inventory resolution:", invErr)
		sessions.Set(c, "message", cartSelectionMessage(invErr))
		return false
	}

	req.InventoryID = inventoryID
	h.repo.InsertCart(c, user, prod, req)
	return true
}

// cartSelectionMessage maps the inventory resolution error to the Persian
// flash message shown on the product page.
func cartSelectionMessage(err error) string {
	switch {
	case errors.Is(err, domain_err.VariantNotSelected):
		return custom_messages.SelectVariantFirst
	case errors.Is(err, domain_err.OutOfStock):
		return custom_messages.VariantIsNotAvailable
	default:
		return domain_err.SomethingWrongHappened
	}
}

func (h *HomeService) CartItemIncrement(c *gin.Context, req *requests.IncreaseCartItemQty) error {
	err := h.repo.IncreaseCartItemCount(c, req)

	if err != nil {
		return err
	}
	return nil
}

func (h *HomeService) CartItemDecrement(c *gin.Context, req *requests.IncreaseCartItemQty) bool {
	err := h.repo.DecreaseCartItemCount(c, req)
	if err != nil {
		fmt.Println("[failed]-[CartItemDecrement]-[error]:", err)
		return false
	}
	return true
}

func (h *HomeService) RemoveCartItem(c *gin.Context, req *requests.IncreaseCartItemQty) bool {
	err := h.repo.DeleteCartItem(c, req)
	if err != nil {
		fmt.Println("[failed]-[RemoveCartItem]-[error]:", err)
		return false
	}

	return true
}

func (h *HomeService) StoreAddress(c *gin.Context, req *requests.StoreAddressRequest) uint {
	id, err := h.repo.CreateOrUpdateAddress(c, req)
	if err != nil {
		fmt.Println("[home_service]-[StoreAddress]-err:", err)
		return 0
	}
	return id
}

// ProcessOrderPayment convert cart to order and remove cart
func (h *HomeService) ProcessOrderPayment(c *gin.Context, zarin *zarinpal.Zarinpal, addressID uint) (*entities.Order, *entities.Payment, uint, error) {

	customer, _ := helpers.GetAuthUser(c)

	// resolve the coupon (if any) against the real cart total
	var discount uint
	var couponID uint
	var couponCode string
	freeShipping := false
	if code := sessions.GET(c, "coupon_code"); code != "" && h.accountSrv != nil {
		itemsTotal := int64(customer.Cart.CartItem.TotalSalePrice)
		productIDs := make([]uint, 0, len(customer.Cart.CartItem.Data))
		for _, it := range customer.Cart.CartItem.Data {
			productIDs = append(productIDs, it.ProductID)
		}
		ctx := account.CouponContext{
			ItemsTotal:   itemsTotal,
			CustomerID:   customer.ID,
			ProductIDs:   productIDs,
			IsFirstOrder: h.accountSrv.CustomerOrderCount(c, customer.ID) == 0,
		}
		if coupon, d, fs, cerr := h.accountSrv.CouponValidate(c, code, ctx); cerr.Code == 0 {
			discount = uint(d)
			couponID = coupon.ID
			couponCode = coupon.Code
			freeShipping = fs
		}
	}

	t := time.Now()
	order, inventoryID, err := h.repo.GenerateOrderFromCart(c, discount, couponID, couponCode, freeShipping, addressID)
	s := time.Since(t)
	fmt.Println("time left : ", s)

	if err != nil {
		if errors.Is(err, domain_err.OutOfStock) {
			return nil, nil, inventoryID, domain_err.OutOfStock
		}
		return nil, nil, 0, domain_err.InternalServerErr
	}

	description := "order id :" + order.OrderNumber

	//paymentURL, authority, statusCode, zarinErr := zarin.NewPaymentRequest(int(order.TotalSalePrice), "http://vivify.ir/checkout/payment/verify", description, "", customer.Mobile)
	// the customer pays the grand total: items + resolved shipping/packaging
	paymentURL, authority, statusCode, zarinErr := zarin.NewPaymentRequest(int(order.GrandTotal), os.Getenv("ZARINPAL_CALLBACKURL"), description, "", customer.Mobile)
	if zarinErr != nil || statusCode != 100 {
		log.Println("[home_service]-[ProcessOrderPayment]-[New ZarinPal Payment Request Error]:", zarinErr)
		return nil, nil, 0, domain_err.InternalServerErr
	}
	log.Println("[ZarinPal New Request Success]:", "paymentURL:", paymentURL, "|authority:", authority, "|statusCode:", statusCode)

	//prepare new payment
	payment := entities.Payment{
		CustomerID:  customer.ID,
		OrderID:     order.ID,
		Authority:   authority,
		Description: description,
		PaymentURL:  paymentURL,
		StatusCode:  statusCode,
		Amount:      order.GrandTotal,
		RefID:       "",
		Status:      0, //pending
	}

	// store new payment in db
	paymentErr := h.repo.CreatePayment(c, &payment)
	if paymentErr != nil {
		return order, nil, 0, paymentErr
	}

	return order, &payment, 0, nil
}

func (h *HomeService) VerifyPayment(c *gin.Context, order *entities.Order, refID string, verified bool) {
	h.repo.OrderPaidSuccessfully(c, order, refID, verified)
}

func (h *HomeService) GetPaymentBy(c *gin.Context, authority string) (*entities.Order, entities.Customer, error) {
	return h.repo.GetPayment(c, authority)
}

func (h *HomeService) ListOrders(c *gin.Context) (pagination.Pagination, error) {
	orderList, err := h.repo.GetPaginatedOrders(c)
	if err != nil {
		return pagination.Pagination{}, err
	}

	//orderList.Rows = responses.ToOrders(orderList.Rows.([]*entities.Order))

	return orderList, nil

}

func (h *HomeService) GetOrderBy(c *gin.Context, orderNumber string) (interface{}, interface{}) {
	order, err := h.repo.GetOrder(c, orderNumber)
	if order == nil || err != nil {
		return nil, err
	}
	return CustomerRes.ToCustomerOrder(order), err
}

// ---------------------------------------------------------------------------
// storefront home feed (new Home6 design)
// ---------------------------------------------------------------------------

// HomeFeed is everything the new storefront home renders.
type HomeFeed struct {
	// rails
	Latest      *responses.HomeProducts
	Discounted  *responses.HomeProducts
	BestSelling *responses.HomeProducts
	// showcases
	Categories *responses.HomeCategories
	Brands     *responses.HomeBrands
	Services   *responses.HomeServices
	Stories    *responses.HomeStories
	// banners / sliders (already grouped by their homepage slot)
	SlidersByPosition map[string][]responses.ProductSlider
	BannersTwo        []responses.Banner
	BannersFour       []responses.Banner
	// hero (image banners of the main placement)
	HeroBanners []responses.SiteBanner
	// amazing strip (all slider products, deduped, in slot order)
	Amazing        []responses.SliderProduct
	AmazingURL     string
	MainSlider     *responses.ProductSlider
	MediaPath      string
	BannerPath     string
	SiteBannerPath string
	// SectionOrder is the admin-configured order of the reorderable middle
	// blocks (see application/usecases/home/sections.go).
	SectionOrder []string
}

// GetHomeFeed loads every block the new home needs. Each block is defensive:
// a failing block degrades to an empty list instead of a blank page.
func (h *HomeService) GetHomeFeed(ctx context.Context) (*HomeFeed, domain_err.CustomError) {
	feed := &HomeFeed{
		Services:  responses.DefaultHomeServices(),
		MediaPath: util.GetProductStoragePath(),
	}
	feed.SectionOrder = h.sectionOrder(ctx)

	products, pErr := h.repo.GetHomeProducts(ctx, 12)
	if pErr == nil {
		feed.Latest = responses.ToHomeProducts(products)
	} else {
		feed.Latest = &responses.HomeProducts{}
	}

	// story strip: real managed stories (active + inside their window), unless
	// the global «نمایش استوری‌ها» switch is off. Each circle shows only the
	// product image; clicking opens the story-mode viewer (video + a draggable
	// product rail). When none are configured the strip is empty and the frozen
	// home template hides it. Falls back to the product-derived strip only when
	// no story service is wired (unit tests).
	if h.storySrv != nil && (h.settingSrv == nil || h.settingSrv.StoriesEnabled(ctx)) {
		if stories, sErr := h.storySrv.Active(ctx); sErr == nil {
			feed.Stories = h.buildHomeStories(stories)
		} else {
			feed.Stories = &responses.HomeStories{}
		}
	} else if h.storySrv == nil {
		feed.Stories = responses.ToHomeStories(products)
	} else {
		feed.Stories = &responses.HomeStories{}
	}

	if products, err := h.repo.GetHomeDiscountedProducts(ctx, 20); err == nil {
		feed.Discounted = responses.ToHomeProducts(products)
	} else {
		feed.Discounted = &responses.HomeProducts{}
	}

	if products, err := h.repo.GetHomeBestSellingProducts(ctx, 10); err == nil {
		feed.BestSelling = responses.ToHomeProducts(products)
	} else {
		feed.BestSelling = &responses.HomeProducts{}
	}

	if categories, err := h.repo.GetHomeCategories(ctx, 20); err == nil {
		feed.Categories = responses.ToHomeCategories(categories)
	} else {
		feed.Categories = &responses.HomeCategories{}
	}

	if brands, err := h.repo.GetHomeBrands(ctx, 20); err == nil {
		feed.Brands = responses.ToHomeBrands(brands)
	} else {
		feed.Brands = &responses.HomeBrands{}
	}

	return feed, domain_err.CustomError{}
}

// buildHomeStories projects managed stories into the storefront strip. Each
// circle carries only the cover image (title is not rendered under it); the
// bottom rail of the story-mode viewer shows exactly the product the admin
// attached to that story.
func (h *HomeService) buildHomeStories(stories []*entities.Story) *responses.HomeStories {
	out := &responses.HomeStories{Data: make([]responses.HomeStory, 0, len(stories))}

	for _, s := range stories {
		if s == nil || len(s.Products) == 0 || s.Products[0] == nil || s.Products[0].Product.ID == 0 {
			continue
		}
		view := responses.ToHomeProduct(&s.Products[0].Product)
		embedKind, embedURL := responses.EmbedInfo(s.VideoURL)

		// draggable bottom rail = exactly the products attached to this story
		rail := make([]responses.HomeProduct, 0, len(s.Products))
		for _, sp := range s.Products {
			if sp == nil || sp.Product.ID == 0 {
				continue
			}
			rail = append(rail, responses.ToHomeProduct(&sp.Product))
		}

		out.Data = append(out.Data, responses.HomeStory{
			ID:        s.ID,
			Title:     s.EffectiveTitle(),
			Image:     view.Image,
			Href:      view.ProductURL(),
			VideoURL:  s.VideoURL,
			EmbedKind: embedKind,
			EmbedURL:  embedURL,
			Products:  responses.HomeProducts{Data: rail},
		})
	}
	return out
}
