package responses

import (
	"shop/domain/entities"
	"shop/pkg/util"
	"strings"
)

// HomeProduct is the compact card the new storefront home renders inside its
// rails (amazing carousel, best-selling, best-discount, category showcase…).
// It carries everything the cards need: image, title, both prices, the
// discount percent and the permalink.
type HomeProduct struct {
	ID              uint
	Title           string
	Slug            string
	Sku             string
	Image           string
	Price           uint
	OriginalPrice   uint
	DiscountPercent uint
	InStock         bool
	CategoryTitle   string
	BrandTitle      string
}

// ProductURL is the storefront permalink of the product.
func (p HomeProduct) ProductURL() string {
	return "/product/" + p.Sku + "/" + p.Slug
}

// HomeProducts is the list wrapper (templates range over .Data).
type HomeProducts struct {
	Data []HomeProduct
}

// ToHomeProduct projects one product into the storefront card view.
func ToHomeProduct(p *entities.Product) HomeProduct {
	view := ToProduct(p)

	out := HomeProduct{
		ID:              p.ID,
		Title:           p.Title,
		Slug:            p.Slug,
		Sku:             p.Sku,
		Price:           view.EffectivePrice,
		OriginalPrice:   view.OriginalPrice,
		DiscountPercent: view.Discount,
		InStock:         view.InStock,
	}
	if view.Images != nil && len(view.Images.Data) > 0 {
		out.Image = view.Images.Data[0].OriginalPath
	}
	if view.Category != nil {
		out.CategoryTitle = view.Category.Title
	}
	if view.Brand != nil {
		out.BrandTitle = view.Brand.Title
	}
	return out
}

// ToHomeProducts projects a product slice into storefront cards.
func ToHomeProducts(products []*entities.Product) *HomeProducts {
	out := &HomeProducts{Data: make([]HomeProduct, 0, len(products))}
	for _, p := range products {
		out.Data = append(out.Data, ToHomeProduct(p))
	}
	return out
}

// ToHomeProductList projects a value slice into storefront cards (the account
// repository returns []entities.Product for the wishlist join).
func ToHomeProductList(products []entities.Product) *HomeProducts {
	out := &HomeProducts{Data: make([]HomeProduct, 0, len(products))}
	for i := range products {
		out.Data = append(out.Data, ToHomeProduct(&products[i]))
	}
	return out
}

// HomeCategory is one circle in the «خرید بر اساس دسته‌بندی» showcase.
type HomeCategory struct {
	ID    uint
	Title string
	Slug  string
	Image string
}

// HomeCategories is the list wrapper.
type HomeCategories struct {
	Data []HomeCategory
}

// ToHomeCategories projects categories into showcase circles.
func ToHomeCategories(categories []*entities.Category) *HomeCategories {
	out := &HomeCategories{Data: make([]HomeCategory, 0, len(categories))}
	for _, c := range categories {
		out.Data = append(out.Data, HomeCategory{
			ID:    c.ID,
			Title: c.Title,
			Slug:  c.Slug,
			Image: c.Image,
		})
	}
	return out
}

// HomeBrand is one logo in the «محبوب‌ترین برندها» strip.
type HomeBrand struct {
	ID    uint
	Title string
	Slug  string
	Image string
}

// HomeBrands is the list wrapper.
type HomeBrands struct {
	Data []HomeBrand
}

// ToHomeBrands projects brands into logo slides.
func ToHomeBrands(brands []*entities.Brand) *HomeBrands {
	out := &HomeBrands{Data: make([]HomeBrand, 0, len(brands))}
	base := util.GetBrandStoragePath()
	for _, b := range brands {
		img := b.Image
		// b.Image is a bare stored filename; the template uses it directly as
		// <img src>, so turn it into a servable URL (skip values that already
		// are absolute/root-relative).
		if img != "" && !strings.HasPrefix(img, "http") && !strings.HasPrefix(img, "/") {
			img = base + img
		}
		out.Data = append(out.Data, HomeBrand{
			ID:    b.ID,
			Title: b.Title,
			Slug:  b.Slug,
			Image: img,
		})
	}
	return out
}

// HomeService is one icon in the «خدمات دیجی‌پرس» row. Services are
// informational shortcuts (no backing table), so the list is static.
type HomeService struct {
	Title string
	Icon  string
	Href  string
}

// HomeServices is the static storefront service row.
type HomeServices struct {
	Data []HomeService
}

// DefaultHomeServices is the service strip shown under the hero slider.
func DefaultHomeServices() *HomeServices {
	return &HomeServices{Data: []HomeService{
		{Title: "دیجی‌پرس جت", Icon: "/assets/images/dkServices/1.png", Href: "/search"},
		{Title: "دریافت وام", Icon: "/assets/images/dkServices/3.png", Href: "/profile"},
		{Title: "حراج استایل", Icon: "/assets/images/dkServices/2.png", Href: "/search"},
		{Title: "سوپرمارکت", Icon: "/assets/images/dkServices/4.png", Href: "/search"},
		{Title: "گیم‌نت", Icon: "/assets/images/dkServices/5.png", Href: "/search"},
		{Title: "دیجی‌پلاس", Icon: "/assets/images/dkServices/6.png", Href: "/profile"},
		{Title: "ارسال سریع", Icon: "/assets/images/dkServices/7.png", Href: "/search"},
	}}
}

// HomeStory is one circle in the «استوری‌ها» strip. The circle shows only the
// cover image (no title underneath); clicking it opens the story-mode viewer
// (video + a draggable product rail). Image/Title come from the linked product.
type HomeStory struct {
	ID        uint
	Title     string
	Image     string
	Href      string // product permalink (fallback / non-JS)
	VideoURL  string
	EmbedKind string // "aparat" | "youtube" | "file" | "link"
	EmbedURL  string
	Products  HomeProducts // bottom rail of the viewer (linked product + latest)
}

// HomeStories is the list wrapper.
type HomeStories struct {
	Data []HomeStory
}

// ToHomeStories builds the story strip from products.
func ToHomeStories(products []*entities.Product) *HomeStories {
	out := &HomeStories{Data: make([]HomeStory, 0, len(products))}
	for _, p := range products {
		view := ToProduct(p)
		image := ""
		if view.Images != nil && len(view.Images.Data) > 0 {
			image = view.Images.Data[0].OriginalPath
		}
		out.Data = append(out.Data, HomeStory{
			Title: p.Title,
			Image: image,
			Href:  "/product/" + p.Sku + "/" + p.Slug,
		})
	}
	return out
}

// ProfileOrderStatus is one «سفارش‌های من» counter on the profile summary.
type ProfileOrderStatus struct {
	Title string
	Icon  string
	Count int
	Href  string
}

// ProfileOrderStatuses is the list wrapper.
type ProfileOrderStatuses struct {
	Data []ProfileOrderStatus
}

// ProfileOrderCounts is the order-status summary of one customer.
type ProfileOrderCounts struct {
	Current   int
	Delivered int
	Returned  int
}

// ToProfileOrderStatuses renders the three status counters.
func ToProfileOrderStatuses(counts ProfileOrderCounts) *ProfileOrderStatuses {
	return &ProfileOrderStatuses{Data: []ProfileOrderStatus{
		{Title: "جاری", Icon: "/assets/images/svg/order/status-processing.svg", Count: counts.Current, Href: "/orders"},
		{Title: "تحویل شده", Icon: "/assets/images/svg/order/status-delivered.svg", Count: counts.Delivered, Href: "/orders"},
		{Title: "مرجوع شده", Icon: "/assets/images/svg/order/status-returned.svg", Count: counts.Returned, Href: "/orders"},
	}}
}

// ProfileMenuItem is one entry of the profile side menu.
type ProfileMenuItem struct {
	Title string
	Href  string
	Icon  string
	Badge int
}

// ProfileMenu is the ordered profile navigation.
type ProfileMenu struct {
	Data []ProfileMenuItem
}

// DefaultProfileMenu is the static profile navigation (the active entry is
// highlighted in the template by comparing .Active with the item href).
func DefaultProfileMenu() *ProfileMenu {
	return &ProfileMenu{Data: []ProfileMenuItem{
		{Title: "خلاصه فعالیت‌ها", Href: "/profile", Icon: "icon-home2Outline"},
		{Title: "سفارش‌ها", Href: "/orders", Icon: "icon-order"},
		{Title: "لیست‌های من", Href: "/wishlist", Icon: "icon-favorite"},
		{Title: "دیدگاه‌ها", Href: "/profile/comments", Icon: "icon-comment"},
		{Title: "آدرس‌ها", Href: "/profile/addresses", Icon: "icon-street"},
		{Title: "کارت‌های هدیه", Href: "/profile/gift-cards", Icon: "icon-giftCard"},
		{Title: "پیغام‌ها", Href: "/profile/notifications", Icon: "icon-notificationOffOutline"},
		{Title: "بازدیدهای اخیر", Href: "/profile/history", Icon: "icon-searchHistory"},
		{Title: "اطلاعات حساب کاربری", Href: "/profile/edit", Icon: "icon-profile"},
	}}
}

// ProfileComment is one of the customer's own reviews.
type ProfileComment struct {
	ID        uint
	ProductID uint
	Title     string
	Rating    int
	Comment   string
	Status    string
	CreatedAt string
}

// ProfileComments is the list wrapper.
type ProfileComments struct {
	Data []ProfileComment
}

// ToProfileComments projects the customer's reviews into the profile list.
func ToProfileComments(reviews []*entities.Review) *ProfileComments {
	out := &ProfileComments{Data: make([]ProfileComment, 0, len(reviews))}
	for _, r := range reviews {
		status := "در انتظار تأیید"
		if r.Status == "approved" {
			status = "تأیید شده"
		}
		out.Data = append(out.Data, ProfileComment{
			ID:        r.ID,
			ProductID: r.ProductID,
			Rating:    r.Rating,
			Comment:   r.Comment,
			Status:    status,
			CreatedAt: r.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return out
}
