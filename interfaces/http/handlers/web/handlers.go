package handlers

import (
	"context"
	"encoding/json"
	errors2 "errors"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	responses "shop/application/dto/admin"
	"shop/application/usecases/account"
	"shop/application/usecases/banner"
	"shop/application/usecases/fee"
	"shop/application/usecases/home"
	sliders "shop/application/usecases/product_slider"
	siteBanner "shop/application/usecases/site_banner"
	"shop/application/usecases/story"
	"shop/bootstrap"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/interfaces/http/response"
	"shop/pkg/helpers"
	"shop/pkg/pagination"
	"shop/pkg/sessions"
	"shop/pkg/util"
)

type PublicHandler struct {
	homeSrv         home.HomeServiceInterface
	bannerSrv       *banner.BannerService
	siteBannerSrv   *siteBanner.SiteBannerService
	slidersSrv      *sliders.ProductSliderService
	feeSrv          *fee.FeeRateService
	accountSrv      *account.AccountService
	searchQueryRepo repositories.SearchQueryRepositoryInterface
	storySrv        *story.StoryService
	dep             *bootstrap.Dependencies
}

func NewPublicHandler(
	homeSrv home.HomeServiceInterface,
	bannerSrv *banner.BannerService,
	siteBannerSrv *siteBanner.SiteBannerService,
	slidersSrv *sliders.ProductSliderService,
	feeSrv *fee.FeeRateService,
	accountSrv *account.AccountService,
	searchQueryRepo repositories.SearchQueryRepositoryInterface,
	storySrv *story.StoryService,
	dep *bootstrap.Dependencies,
) PublicHandler {
	return PublicHandler{
		homeSrv:         homeSrv,
		bannerSrv:       bannerSrv,
		siteBannerSrv:   siteBannerSrv,
		slidersSrv:      slidersSrv,
		feeSrv:          feeSrv,
		accountSrv:      accountSrv,
		searchQueryRepo: searchQueryRepo,
		storySrv:        storySrv,
		dep:             dep,
	}
}

func (p PublicHandler) Index(c *gin.Context) {
	//20 latest
	//20 random /-
	//20 lowest quantity
	//10 category
	//filter by price
	//filter by quantity
	//pagination in selected category

	products, err := p.homeSrv.GetProducts(context.TODO(), 20)
	if err.Code == 404 {
		c.JSON(200, gin.H{"err": 404})
		return
	}
	if err.Code == 500 {
		c.JSON(200, gin.H{"err": 500})
		return
	}

	categories, cErr := p.homeSrv.GetCategories(context.TODO(), 20)
	if cErr.Code == 404 {
		c.JSON(200, gin.H{"err": 404})
		return
	}
	if cErr.Code == 500 {
		c.JSON(200, gin.H{"err": 500})
		return
	}

	c.JSON(200, gin.H{
		"PRODUCTS":   products,
		"CATEGORIES": categories,
	})
	//	response.Render(c, http.StatusFound, "home", gin.H{
	//			"TITLE":      "home page",
	//			"PRODUCTS":   "",
	//			"CATEGORIES": "",
	//		})
	return
}

// recordSearch persists a storefront search term for the admin report. It is
// best-effort: a logging failure must never break the search response.
func (p PublicHandler) recordSearch(c *gin.Context, term, source string, resultCount int) {
	if p.searchQueryRepo == nil {
		return
	}
	var customerID uint
	if customer, ok := helpers.GetAuthUser(c); ok {
		customerID = customer.ID
	}
	_ = p.searchQueryRepo.Record(c, term, customerID, source, resultCount)
}

func (p PublicHandler) ShowProductsByCategory(c *gin.Context) {

	productPagination, err := p.homeSrv.ListProductByCategorySlug(c, c.Param("category_slug"))
	if err != nil {
		//هر خطایی به جز خطای مرتبط با پیدانکردن رکورد اگر وجود داشت اون خطا رو نشون میدیم
		//در غیر این صورت پیغام رکورد یافت نشد به کاربر نشون داده میشه :)
		if !errors2.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(200, gin.H{
				"msg": domain_err.SomethingWrongHappened,
			})
			return
		}
	}

	response.CustomerRender(c, http.StatusFound, "search",
		gin.H{
			"TITLE":          "search",
			"PAGINATION":     productPagination,
			"MEDIA_PATH":     util.GetProductStoragePath(),
			"PrimaryMessage": domain_err.RecordNotFound,
		},
	)
	return

}

// SearchProducts renders the free-text search results page (GET /search?q=...)
// with the same paginated "search" template used for categories: pressing
// Enter in the header search box lands here instead of a single product page,
// while clicking a live suggestion still opens that product directly.
func (p PublicHandler) SearchProducts(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		response.CustomerRender(c, http.StatusOK, "search",
			gin.H{
				"TITLE":          "جستجو",
				"QUERY":          "",
				"PAGINATION":     pagination.Pagination{},
				"MEDIA_PATH":     util.GetProductStoragePath(),
				"PrimaryMessage": "عبارت جستجو را وارد کنید",
			},
		)
		return
	}

	productPagination, err := p.homeSrv.SearchProducts(c, query)
	// record the search term for the admin «کلمات جستجوی کاربران» report
	p.recordSearch(c, query, "web", int(productPagination.TotalRows))
	if err != nil {
		//هر خطایی به جز خطای مرتبط با پیدانکردن رکورد اگر وجود داشت اون خطا رو نشون میدیم
		//در غیر این صورت پیغام رکورد یافت نشد به کاربر نشون داده میشه :)
		if !errors2.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(200, gin.H{
				"msg": domain_err.SomethingWrongHappened,
			})
			return
		}
	}

	response.CustomerRender(c, http.StatusOK, "search",
		gin.H{
			"TITLE":          "نتایج جستجو برای «" + query + "»",
			"QUERY":          query,
			"PAGINATION":     productPagination,
			"MEDIA_PATH":     util.GetProductStoragePath(),
			"PrimaryMessage": "محصولی با این مشخصات یافت نشد",
		},
	)
	return

}

// HomePage renders the new storefront home: the hero image slider, the
// curated product rails (amazing / best-selling / best-discount), the category
// circles, the brand strip and the promotion banners — all fed by real data.
func (p PublicHandler) HomePage(c *gin.Context) {
	feed, err := p.homeSrv.GetHomeFeed(c.Request.Context())
	if err.Code != 0 {
		response.Error500(c)
		return
	}

	slidersByPosition := map[string][]responses.ProductSlider{}
	if active, sErr := p.slidersSrv.ActiveSliders(c); sErr == nil {
		for position, views := range responses.SlidersByPosition(active) {
			for i := range views {
				views[i].MediaPath = util.GetProductStoragePath()
			}
			slidersByPosition[position] = views
		}
	}
	feed.SlidersByPosition = slidersByPosition

	// hero image banners for the redesigned home: the admin-managed
	// site_banners with placement=main (the «بنر اسلایدر اصلی») drive the
	// full-width hero. When the admin has not created any, fall back to the
	// bundled design set (all 14 images, native 2880x600) so the hero never
	// renders empty.
	feed.HeroBanners = defaultHeroBanners()
	if active, sErr := p.siteBannerSrv.Active(c, entities.SiteBannerPlacementMain); sErr == nil && len(active) > 0 {
		feed.HeroBanners = responses.ToSiteBanners(active).Data
	}

	// promotion banners split by their layout (2-up / 4-up)
	if active, bErr := p.bannerSrv.Active(c); bErr == nil {
		for _, b := range responses.ToBanners(active).Data {
			if b.Layout == entities.BannerLayoutFour {
				feed.BannersFour = append(feed.BannersFour, b)
			} else {
				feed.BannersTwo = append(feed.BannersTwo, b)
			}
		}
	}

	// amazing strip: every published slider's products flattened in slot
	// order, deduped by product id (same rule as /home2)
	seen := make(map[uint]struct{}, 16)
	for _, slot := range entities.SliderPositions() {
		for _, slider := range slidersByPosition[slot.Value] {
			if feed.AmazingURL == "" {
				feed.AmazingURL = slider.CatalogURL
			}
			for _, product := range slider.Products {
				if _, dup := seen[product.ProductID]; dup {
					continue
				}
				seen[product.ProductID] = struct{}{}
				feed.Amazing = append(feed.Amazing, product)
			}
		}
	}

	// the first published main slider powers the «پیشنهاد ویژه» card
	for _, slider := range slidersByPosition[entities.SliderPositionMain] {
		view := slider
		view.MediaPath = util.GetProductStoragePath()
		feed.MainSlider = &view
		break
	}

	feed.MediaPath = util.GetProductStoragePath()
	feed.BannerPath = util.GetBannerStoragePath()
	feed.SiteBannerPath = util.GetSiteBannerStoragePath()

	// story-mode viewer data (consumed by the inline script in home.html)
	storiesJSON := "[]"
	if feed.Stories != nil && len(feed.Stories.Data) > 0 {
		if b, e := json.Marshal(feed.Stories.Data); e == nil {
			storiesJSON = string(b)
		}
	}

	// header strip banner (site_banners / placement=header) — empty hides it
	var headerBanner *responses.SiteBanner
	if active, sErr := p.siteBannerSrv.Active(c, entities.SiteBannerPlacementHeader); sErr == nil && len(active) > 0 {
		headerBanner = responses.ToSiteBanner(active[0])
	}

	response.CustomerRender(c, 200, "home", gin.H{
		"TITLE":               "صفحه اصلی فروشگاه",
		"FEED":                feed,
		"SLIDERS":             slidersByPosition,
		"BANNERS_TWO":         responses.Banners{Data: feed.BannersTwo},
		"BANNERS_FOUR":        responses.Banners{Data: feed.BannersFour},
		"MAIN_SLIDER":         feed.MainSlider,
		"MAIN_SLIDER_BANNERS": feed.HeroBanners,
		"HEADER_BANNER":       headerBanner,
		"POPULAR_SEARCHES":    popularSearches(),
		"STORIES_JSON":        template.JS(storiesJSON),
		"BANNER_PATH":         util.GetBannerStoragePath(),
		"SITE_BANNER_PATH":    util.GetSiteBannerStoragePath(),
		"MEDIA_PATH":          util.GetProductStoragePath(),
		"SECTION_ORDER":       feed.SectionOrder,
	})
}

// popularSearches is the static «جستجوهای پرطرفدار» strip of the header.
func popularSearches() []string {
	return []string{"گوشی موبایل", "هدفون بی‌سیم", "لپ‌تاپ", "ساعت هوشمند", "کالای دیجیتال", "لوازم خانگی"}
}

// defaultHeroBanners is the bundled hero set (public/images/mainSlider) used
// by the redesigned home. It ships every design image (1..14, desktop +
// mobile) at the native 2880x600 / 640x480 aspect ratio so the hero never
// crops or distorts.
func defaultHeroBanners() []responses.SiteBanner {
	slides := make([]responses.SiteBanner, 0, 14)
	for i := 1; i <= 14; i++ {
		name := strconv.Itoa(i)
		ext := ".webp"
		if i >= 10 {
			ext = ".jpg"
		}
		slides = append(slides, responses.SiteBanner{
			Title:       "اسلایدر " + name,
			Image:       "/assets/images/mainSlider/" + name + ext,
			MobileImage: "/assets/images/mainSlider/mobile/" + name + ext,
		})
	}
	return slides
}

func (p PublicHandler) HomePage2(c *gin.Context) {
	bannersTwo := responses.Banners{}
	bannersFour := responses.Banners{}
	if active, err := p.bannerSrv.Active(c); err == nil {
		for _, b := range responses.ToBanners(active).Data {
			if b.Layout == entities.BannerLayoutFour {
				bannersFour.Data = append(bannersFour.Data, b)
			} else {
				bannersTwo.Data = append(bannersTwo.Data, b)
			}
		}
	}

	slidersByPosition := map[string][]responses.ProductSlider{}
	if active, err := p.slidersSrv.ActiveSliders(c); err == nil {
		for position, views := range responses.SlidersByPosition(active) {
			for i := range views {
				views[i].MediaPath = util.GetProductStoragePath()
			}
			slidersByPosition[position] = views
		}
	}

	// /home2 renders one «شگفت‌انگیزها» strip: every published slider's
	// products flattened in slot order, deduped by product id, so the admin
	// can fill any slot (or several) and the carousel stays in sync with home.
	amazingProducts := make([]responses.SliderProduct, 0, 16)
	amazingURL := ""
	seenProducts := make(map[uint]struct{}, 16)
	for _, slot := range entities.SliderPositions() {
		for _, slider := range slidersByPosition[slot.Value] {
			if amazingURL == "" {
				amazingURL = slider.CatalogURL
			}
			for _, product := range slider.Products {
				if _, dup := seenProducts[product.ProductID]; dup {
					continue
				}
				seenProducts[product.ProductID] = struct{}{}
				amazingProducts = append(amazingProducts, product)
			}
		}
	}

	// header banner — خالی یعنی «بنری برای نمایش نداریم» و قالب کلاً حذفش می‌کند
	var headerBanner *responses.SiteBanner
	if active, err := p.siteBannerSrv.Active(c, entities.SiteBannerPlacementHeader); err == nil && len(active) > 0 {
		headerBanner = responses.ToSiteBanner(active[0])
	}

	// بنر تصویری اسلایدر اصلی (site_banners/placement=main) — خالی یعنی حذف کل بخش
	heroBanners := make([]responses.SiteBanner, 0, 4)
	if active, err := p.siteBannerSrv.Active(c, entities.SiteBannerPlacementMain); err == nil {
		heroBanners = responses.ToSiteBanners(active).Data
	}

	// اسلایدر اصلی — اولین اسلایدر منتشرشده در جایگاه main
	var mainSlider *responses.ProductSlider
	for _, slider := range slidersByPosition[entities.SliderPositionMain] {
		view := slider
		view.MediaPath = util.GetProductStoragePath()
		mainSlider = &view
		break
	}

	response.CustomerRender(c, 200, "home2", gin.H{
		"TITLE":               "صفحه اصلی فروشگاه",
		"BANNERS_TWO":         bannersTwo,
		"BANNERS_FOUR":        bannersFour,
		"SLIDERS":             slidersByPosition,
		"AMAZING":             amazingProducts,
		"AMAZING_URL":         amazingURL,
		"HEADER_BANNER":       headerBanner,
		"SITE_BANNER_PATH":    util.GetSiteBannerStoragePath(),
		"MAIN_SLIDER":         mainSlider,
		"MAIN_SLIDER_BANNERS": heroBanners,
		"BANNER_PATH":         util.GetBannerStoragePath(),
		"MEDIA_PATH":          util.GetProductStoragePath(),
	})
}

func (p PublicHandler) SingleProduct(c *gin.Context) {

	//get single product with its recommendations product
	product, recommendations, err := p.homeSrv.GetSingleProduct(c, c.Param("product_sku"), c.Param("product_slug"))
	primaryMessage := ""
	if err.Code > 0 {
		if err.Code == 404 {
			primaryMessage = err.DisplayMessage
		} else {
			response.Error500(c)
			return
		}
	}

	groups, variantsJSON := buildVariantPickerData(product)

	// reviews + wishlist state (only meaningful for a real product)
	var productID uint
	if raw, ok := product["_id"].(string); ok {
		if id, perr := strconv.ParseUint(raw, 10, 64); perr == nil {
			productID = uint(id)
		}
	}
	reviews, reviewCount, reviewAvg, _ := p.accountSrv.ReviewList(c, productID)
	wishlisted := false
	if customer, authed := helpers.GetAuthUser(c); authed {
		wishlisted = p.accountSrv.IsWishlisted(c, customer.ID, productID)
	}

	response.CustomerRender(c, http.StatusFound, "single_product",
		gin.H{
			"PRODUCT":         product,
			"RECOMMENDATIONS": recommendations,
			"PrimaryMessage":  primaryMessage,
			"MEDIA_PATH":      util.GetProductStoragePath(),
			"VARIANT_GROUPS":  groups,
			"VARIANTS_JSON":   variantsJSON,
			// reviews & wishlist
			"REVIEWS":      reviews,
			"REVIEW_COUNT": reviewCount,
			"REVIEW_AVG":   reviewAvg,
			"WISHLISTED":   wishlisted,
			// structured data for search engines
			"PRODUCT_JSONLD": buildProductJSONLD(product, c),
			// variants of this product already sitting in the cart: the picker
			// swaps «افزودن به سبد» for «مشاهده سبد خرید» per combination
			"CART_INVENTORY_IDS_JSON": cartInventoryIDsJSON(c, product),
		})
	return
}

// buildProductJSONLD produces schema.org/Product JSON for the single-product
// page. It is defensive: any missing field is simply omitted.
func buildProductJSONLD(product map[string]interface{}, c *gin.Context) string {
	p, _ := product["product"].(map[string]interface{})
	if p == nil {
		return ""
	}
	title, _ := p["Title"].(string)
	sku, _ := p["Sku"].(string)
	slug, _ := p["Slug"].(string)
	desc, _ := p["Description"].(string)

	price := 0
	switch v := p["SalePrice"].(type) {
	case int64:
		price = int(v)
	case int:
		price = v
	case float64:
		price = int(v)
	}
	available := true
	if raw, ok := product["in_stock"]; ok {
		if b, ok := raw.(bool); ok {
			available = b
		}
	}

	scheme := "https"
	if c.Request.TLS == nil {
		scheme = "http"
	}
	url := scheme + "://" + c.Request.Host + "/product/" + sku + "/" + slug

	obj := map[string]interface{}{
		"@context": "https://schema.org",
		"@type":    "Product",
		"name":     title,
		"sku":      sku,
		"url":      url,
	}
	if desc != "" {
		obj["description"] = desc
	}
	if price > 0 {
		availability := "https://schema.org/OutOfStock"
		if available {
			availability = "https://schema.org/InStock"
		}
		obj["offers"] = map[string]interface{}{
			"@type":         "Offer",
			"price":         price,
			"priceCurrency": "IRR",
			"availability":  availability,
			"url":           url,
		}
	}
	b, _ := json.Marshal(obj)
	return string(b)
}

// cartInventoryIDsJSON serializes the inventory ids of this product that the
// logged-in customer already has in the cart (e.g. [2,7]).
func cartInventoryIDsJSON(c *gin.Context, product map[string]interface{}) string {
	ids := []uint{}
	if raw, ok := product["_id"].(string); ok {
		if productID, err := strconv.ParseUint(raw, 10, 64); err == nil {
			if customer, authed := helpers.GetAuthUser(c); authed {
				for _, item := range customer.Cart.CartItem.Data {
					if item.ProductID == uint(productID) {
						ids = append(ids, item.InventoryID)
					}
				}
			}
		}
	}
	payload, _ := json.Marshal(ids)
	return string(payload)
}

// VariantGroupValue is one selectable value inside a variant group.
type VariantGroupValue struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Hex   string `json:"hex"`
}

// VariantGroup is one attribute (e.g. رنگ) with its distinct values,
// rendered as swatches (color) or boxes (everything else).
type VariantGroup struct {
	AttributeID int64               `json:"attribute_id"`
	Title       string              `json:"title"`
	IsColor     bool                `json:"is_color"`
	Values      []VariantGroupValue `json:"values"`
}

// variantJSON is one sellable combination for the picker script.
type variantJSON struct {
	ID          int64   `json:"id"`
	ValueIDs    []int64 `json:"value_ids"`
	Effective   int64   `json:"effective"`
	Price       int64   `json:"price"`
	Percent     int64   `json:"percent"`
	HasDiscount bool    `json:"has_discount"`
	Available   int64   `json:"available"`
}

// buildVariantPickerData groups the read-model inventories by attribute
// (deterministic order) and serializes the combinations for the picker
// script. Stock-only rows (no attribute links) contribute combinations
// but no groups.
func buildVariantPickerData(product map[string]interface{}) ([]VariantGroup, string) {
	var inventories map[string]entities.Inventory
	if raw, ok := product["inventories"]; ok {
		inventories, _ = raw.(map[string]entities.Inventory)
	}

	// numeric inventory ids, ascending (map order is random)
	ids := make([]int64, 0, len(inventories))
	for key := range inventories {
		if id, err := strconv.ParseInt(key, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	groups := map[int64]*VariantGroup{}
	groupOrder := []int64{}
	variants := make([]variantJSON, 0, len(ids))

	for _, id := range ids {
		inv := inventories[strconv.FormatInt(id, 10)]
		valueIDs := make([]int64, 0, len(inv.Attributes))
		for _, attr := range inv.Attributes {
			if attr.AttributeID == 0 && attr.AttributeValueID == 0 {
				continue
			}
			valueIDs = append(valueIDs, attr.AttributeValueID)

			g, ok := groups[attr.AttributeID]
			if !ok {
				g = &VariantGroup{
					AttributeID: attr.AttributeID,
					Title:       attr.AttributeTitle,
					IsColor:     attr.IsColor,
				}
				groups[attr.AttributeID] = g
				groupOrder = append(groupOrder, attr.AttributeID)
			}
			if attr.IsColor {
				g.IsColor = true
			}
			seen := false
			for _, v := range g.Values {
				if v.ID == attr.AttributeValueID {
					seen = true
					break
				}
			}
			if seen {
				continue
			}
			hex := ""
			if attr.IsColor {
				hex = attr.ColorHex
			}
			g.Values = append(g.Values, VariantGroupValue{
				ID:    attr.AttributeValueID,
				Title: attr.AttributeValueTitle,
				Hex:   hex,
			})
		}

		variants = append(variants, variantJSON{
			ID:          inv.InventoryID,
			ValueIDs:    valueIDs,
			Effective:   inv.EffectivePrice,
			Price:       inv.Price,
			Percent:     inv.DiscountPercent,
			HasDiscount: inv.HasDiscount,
			Available:   inv.Available,
		})
	}

	out := make([]VariantGroup, 0, len(groupOrder))
	for _, attrID := range groupOrder {
		out = append(out, *groups[attrID])
	}
	payload, _ := json.Marshal(variants)
	return out, string(payload)
}

func (p PublicHandler) Shipping(c *gin.Context) {
	customer, ok := helpers.GetAuthUser(c)
	if !ok || customer.ID == 0 {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	if customer.Cart.CartItem.TotalItemCount <= 0 {
		c.Redirect(http.StatusFound, "/checkout/cart")
		return
	}

	// fee quote from the cart items total (the same rule the order stores)
	quote := p.feeSrv.Quote(c, customer.Cart.CartItem.TotalSalePrice)

	// coupon (if any) already validated & stored in the session
	code, discountStr, freeShipStr := p.couponView(c)
	freeShipping := freeShipStr != ""
	var discount uint
	if discountStr != "" {
		if d, perr := strconv.ParseUint(discountStr, 10, 64); perr == nil {
			discount = uint(d)
		}
	}

	// mirror the order's grand-total math so the page matches the real charge:
	// free shipping waives the shipping fee, then the discount is subtracted.
	shippingFee, grand, discount := checkoutGrandTotal(
		customer.Cart.CartItem.TotalSalePrice, quote.Shipping, quote.Packaging, discount, freeShipping)

	// saved addresses + the one currently selected for this checkout
	addresses, _ := p.accountSrv.AddressList(c, customer.ID)
	selectedID := formUint(c, "address_id")
	if selectedID == 0 {
		if v, perr := strconv.ParseUint(sessions.GET(c, "selected_address_id"), 10, 64); perr == nil {
			selectedID = uint(v)
		}
	}

	response.CustomerRender(c, http.StatusOK, "shipping",
		gin.H{
			"TITLE":                "اطلاعات ارسال",
			"SHIPPING_FEE":         shippingFee,
			"PACKAGING_FEE":        quote.Packaging,
			"SHIPPING_FREE":        quote.Free || freeShipping,
			"FREE_THRESHOLD":       quote.Threshold,
			"GRAND_TOTAL":          grand,
			"SHIPPING_TITLE":       quote.ShipTitle,
			"PACKAGING_TITLE":      quote.PackTitle,
			"ADDRESSES":            addresses,
			"SELECTED_ADDRESS_ID":  selectedID,
			"COUPON":               code,
			"COUPON_DISCOUNT":      discount,
			"COUPON_FREE_SHIPPING": freeShipping,
		})
	return
}

// profileShellData builds the shared sidebar/menu data every new profile page
// needs (the order-status counters + the profile navigation).
func (p PublicHandler) profileShellData(c *gin.Context) gin.H {
	data := gin.H{
		"ACTIVE":       "orders",
		"PROFILE_MENU": summaryMenu(nil),
		"MEDIA_PATH":   util.GetProductStoragePath(),
	}
	cid, ok := currentCustomerID(c)
	if !ok {
		return data
	}
	if summary, err := p.accountSrv.ProfileSummary(c, cid); err.Code == 0 {
		data["ORDERSTAT"] = summaryOrderStats(summary)
		if data["PROFILE_MENU"] == nil {
			data["PROFILE_MENU"] = summaryMenu(summary)
		}
	}
	return data
}

func (p PublicHandler) ShowOrderList(c *gin.Context) {

	orderPaginations, err := p.homeSrv.ListOrders(c)
	if err != nil || orderPaginations.Rows == nil {
		if !errors2.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(200, gin.H{
				"msg": domain_err.SomethingWrongHappened,
			})
			return
		}
	}

	data := p.profileShellData(c)
	data["TITLE"] = "لیست سفارشات"
	data["PAGINATION"] = orderPaginations
	tab := strings.TrimSpace(c.Query("tab"))
	if tab == "" {
		tab = "current"
	}
	data["TAB"] = tab
	if err != nil || orderPaginations.Rows == nil {
		data["PAGINATION"] = nil
		response.CustomerRender(c, http.StatusOK, "profile_page", data)
		return
	}

	response.CustomerRender(c, http.StatusOK, "profile_page", data)
	return
}

func (p PublicHandler) ShowOrderDetails(c *gin.Context) {
	q := c.Param("order_number")
	order, err := p.homeSrv.GetOrderBy(c, q)
	if err != nil || order == nil {
		log.Println("---- [public - handlers]-[ShowOrderDetails]----", err)
		c.JSON(http.StatusOK, gin.H{
			"msg": domain_err.SomethingWrongHappened,
		})
		return
	}

	data := p.profileShellData(c)
	data["TITLE"] = "جزییات سفارش"
	data["ACTIVE"] = "order_detail"
	data["DATA"] = order
	response.CustomerRender(c, http.StatusOK, "profile_page", data)
	return
}

// SliderCatalog is the «مشاهده همه» page of a product slider: every product
// the slider points at (or its whole category scope) with pagination.
func (p PublicHandler) SliderCatalog(c *gin.Context) {
	slider, err := p.slidersSrv.BySlug(c, c.Param("slug"))
	if err != nil || !slider.IsVisibleNow(time.Now()) {
		response.CustomerRender(c, http.StatusNotFound, "404", gin.H{
			"TITLE": "صفحه یافت نشد",
		})
		return
	}

	page, pageErr := p.slidersSrv.Catalog(c, slider)
	view := responses.ToSlider(slider)

	data := gin.H{
		"TITLE":       view.Title,
		"SLIDER":      view,
		"MEDIA_PATH":  util.GetProductStoragePath(),
		"BANNER_PATH": util.GetBannerStoragePath(),
	}
	if pageErr != nil {
		data["PRIMARY_MESSAGE"] = "محصولی در این بخش یافت نشد"
		data["PAGINATION"] = nil
	} else {
		data["PAGINATION"] = page
	}

	response.CustomerRender(c, http.StatusOK, "catalog", data)
	return
}
