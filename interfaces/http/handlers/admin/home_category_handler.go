package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"shop/application/usecases/home"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/infrastructure/messages"
	"shop/interfaces/http/response"
	"shop/pkg/sessions"

	"github.com/gin-gonic/gin"
)

// IndexHomeCategories renders the curated homepage category picker: every
// category (with an image) as a checkbox, pre-checked with the current
// selection. The order of the checked boxes is the display order.
func (a *AdminHandler) IndexHomeCategories(c *gin.Context) {
	categories, cErr := a.categorySrv.GetAllCategories(c)
	if cErr.Code > 0 {
		response.Error500(c)
		return
	}

	curated, _ := a.homeCategorySrv.Index(c)
	selected := make(map[uint]bool, len(curated))
	for _, hc := range curated {
		selected[hc.CategoryID] = true
	}

	response.Render(c, http.StatusOK, "admin_index_home_categories", gin.H{
		"TITLE":      "دسته‌بندی‌های صفحه اصلی",
		"CATEGORIES": categories,
		"SELECTED":   selected,
	})
}

// StoreHomeCategories saves the curated set from the posted category_ids[].
func (a *AdminHandler) StoreHomeCategories(c *gin.Context) {
	_ = c.Request.ParseForm()

	seen := map[uint]bool{}
	ids := make([]uint, 0, 16)
	for _, raw := range c.Request.PostForm["category_ids[]"] {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || id == 0 || seen[uint(id)] {
			continue
		}
		seen[uint(id)] = true
		ids = append(ids, uint(id))
	}

	if err := a.homeCategorySrv.Replace(c, ids); err != nil {
		log.Println("-- failed to save home categories: ", err)
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/home-categories")
		return
	}

	sessions.Set(c, "message", custom_messages.ProductUpdatedSuccessfully)
	c.Redirect(http.StatusFound, "/admins/home-categories")
}

// homeSection is one card of the homepage «mockup» overview page.
type homeSection struct {
	Title  string
	Desc   string
	Manage string // admin URL to manage the section ("" = no admin yet)
	Status string // short status text
	Icon   string
}

// homeSketchItem is one block of the homepage wireframe (sketch) shown on the
// overview page. The slice order mirrors the real storefront home.html layout
// top → bottom, so the admin can see exactly where each overview setting lands.
type homeSketchItem struct {
	Kind    string   // header, hero, slider, services, amazing, banners, categories, products, brands, sliders, footer
	Title   string   // section title
	Icon    string   // FontAwesome 4.7 icon name
	Span    string   // "full" = full-bleed block, "" = inset block
	Status  string   // short status text
	Manage  string   // admin URL to manage the section ("" = no admin page)
	Note    string   // one-line description of what this block renders
	Items   []string // optional: real configured item names shown inside the block
	Key     string   // section key (only set for reorderable middle blocks)
	Reorder bool     // true = draggable in the sketch
}

// IndexHomeSections renders a visual sketch (wireframe) of the homepage plus a
// card list. The sketch mirrors the real home.html section order so it is clear
// where each «نمای کلی» setting takes effect.
func (a *AdminHandler) IndexHomeSections(c *gin.Context) {
	sections := []homeSection{
		{Title: "استوری", Desc: "دایره‌های استوری بالای صفحه", Manage: "/admins/stories", Status: "قابل مدیریت", Icon: "fa-circle-o"},
		{Title: "اسلایدر اصلی (تصاویر)", Desc: "بنر تصویری تمام‌عرض بالای صفحه", Manage: "/admins/site-banners?placement=main", Status: "بنر سایت", Icon: "fa-image"},
		{Title: "کارت محصولات اسلایدر اصلی", Desc: "کارت «پیشنهاد ویژه» زیر بنر", Manage: "/admins/sliders?position=main", Status: "اسلایدرها", Icon: "fa-th-large"},
		{Title: "خرید بر اساس دسته‌بندی", Desc: "دایره‌های تصاویر دسته‌بندی", Manage: "/admins/home-categories", Status: "قابل مدیریت", Icon: "fa-th"},
		{Title: "بنرهای پروموشن (۲ و ۴)", Desc: "بنرهای میانی صفحه", Manage: "/admins/banners", Status: "بنرها", Icon: "fa-image"},
		{Title: "پرفروش‌ترین کالاها", Desc: "محصولات پرفروش", Manage: "", Status: "خودکار", Icon: "fa-fire"},
		{Title: "محبوب‌ترین برندها", Desc: "برندهای محبوب", Manage: "/admins/brands", Status: "برندها", Icon: "fa-star"},
		{Title: "اسلایدرهای میانی / قبل فوتر", Desc: "اسلایدرهای محصولات", Manage: "/admins/sliders", Status: "اسلایدرها", Icon: "fa-sliders"},
		{Title: "بنر هدر", Desc: "بنر بالای صفحه (هدر)", Manage: "/admins/site-banners?placement=header", Status: "بنر سایت", Icon: "fa-header"},
	}

	// real configured items, to show «چه چیزی کجا قرار گرفته»
	var catTitles []string
	if curated, err := a.homeCategorySrv.Index(c); err == nil {
		for _, hc := range curated {
			if hc == nil || hc.Category.ID == 0 {
				continue
			}
			catTitles = append(catTitles, hc.Category.Title)
		}
	}
	var mainBannerTitles []string
	if active, err := a.siteBannerSrv.Active(c, entities.SiteBannerPlacementMain); err == nil {
		for _, b := range active {
			if b == nil {
				continue
			}
			mainBannerTitles = append(mainBannerTitles, b.Title)
		}
	}

	// middle (reorderable) blocks, keyed by section key
	middle := map[string]homeSketchItem{
		home.SectionAmazing:             {Kind: "amazing", Key: home.SectionAmazing, Reorder: true, Title: "پیشنهاد شگفت‌انگیز", Icon: "fa-bolt", Status: "اسلایدرها", Manage: "/admins/sliders", Note: "محصولات اسلایدرهای منتشرشده"},
		home.SectionBannersTwo:          {Kind: "banners", Key: home.SectionBannersTwo, Reorder: true, Title: "بنرهای پروموشن (۲تایی)", Icon: "fa-image", Span: "wide", Status: "بنرها", Manage: "/admins/banners", Note: "دو بنر کنار هم"},
		home.SectionCategories:          {Kind: "categories", Key: home.SectionCategories, Reorder: true, Title: "خرید بر اساس دسته‌بندی", Icon: "fa-th", Span: "full", Status: "قابل مدیریت", Manage: "/admins/home-categories", Note: "دایره‌های تصاویر دسته‌بندی", Items: catTitles},
		home.SectionBannersFour:         {Kind: "banners", Key: home.SectionBannersFour, Reorder: true, Title: "بنرهای پروموشن (۴تایی)", Icon: "fa-image", Span: "wide", Status: "بنرها", Manage: "/admins/banners", Note: "چهار بنر کنار هم"},
		home.SectionBestSelling:         {Kind: "products", Key: home.SectionBestSelling, Reorder: true, Title: "پرفروش‌ترین کالاها", Icon: "fa-fire", Status: "خودکار", Note: "محصولات پرفروش"},
		home.SectionBrands:              {Kind: "brands", Key: home.SectionBrands, Reorder: true, Title: "محبوب‌ترین برندها", Icon: "fa-star", Status: "برندها", Manage: "/admins/brands", Note: "برندهای فعال"},
		home.SectionDiscounted:          {Kind: "products", Key: home.SectionDiscounted, Reorder: true, Title: "منتخب محصولات تخفیف و حراج", Icon: "fa-gift", Status: "خودکار", Note: "محصولات تخفیف‌دار"},
		home.SectionSlidersMid:          {Kind: "sliders", Key: home.SectionSlidersMid, Reorder: true, Title: "اسلایدرهای میانی", Icon: "fa-sliders", Status: "اسلایدرها", Manage: "/admins/sliders", Note: "جایگاه after_slider / mid_content / after_categories"},
		home.SectionLatest:              {Kind: "products", Key: home.SectionLatest, Reorder: true, Title: "جدیدترین محصولات", Icon: "fa-clock-o", Status: "خودکار", Note: "آخرین محصولات"},
		home.SectionSlidersBeforeFooter: {Kind: "sliders", Key: home.SectionSlidersBeforeFooter, Reorder: true, Title: "اسلایدرهای قبل از فوتر", Icon: "fa-sliders", Status: "اسلایدرها", Manage: "/admins/sliders", Note: "جایگاه before_footer"},
	}

	// fixed (non-draggable) blocks around the reorderable middle run
	fixedTop := []homeSketchItem{
		{Kind: "header", Title: "هدر سایت + بنر هدر", Icon: "fa-header", Span: "full", Status: "بنر سایت", Manage: "/admins/site-banners?placement=header", Note: "بالاترین ناحیهٔ صفحه؛ بنر هدر در بالای هدر"},
		{Kind: "hero", Title: "اسلایدر اصلی (تصاویر تمام‌عرض)", Icon: "fa-image", Span: "full", Status: "بنر سایت", Manage: "/admins/site-banners?placement=main", Note: "بنر تصویری تمام‌عرض زیر هدر", Items: mainBannerTitles},
		{Kind: "slider", Title: "کارت محصولات اسلایدر اصلی", Icon: "fa-th-large", Status: "اسلایدرها", Manage: "/admins/sliders?position=main", Note: "کارت «پیشنهاد ویژه» زیر بنر"},
		{Kind: "services", Title: "خدمات فروشگاه", Icon: "fa-handshake-o", Span: "full", Status: "ثابت", Note: "۴ آیتم خدمات (ثابت)"},
	}
	fixedBottom := []homeSketchItem{
		{Kind: "footer", Title: "فوتر سایت", Icon: "fa-th", Span: "full", Status: "ثابت", Note: "پایان صفحه"},
	}

	sketch := append([]homeSketchItem{}, fixedTop...)
	for _, k := range a.homeSectionOrder(c) {
		if it, ok := middle[k]; ok {
			sketch = append(sketch, it)
		}
	}
	sketch = append(sketch, fixedBottom...)

	response.Render(c, http.StatusOK, "admin_index_home_sections", gin.H{
		"TITLE":    "نمای کلی بخش‌های صفحه اصلی",
		"SECTIONS": sections,
		"SKETCH":   sketch,
	})
}

// homeSectionOrder returns the admin-configured middle-section order, or the
// default when nothing has been saved yet.
func (a *AdminHandler) homeSectionOrder(c *gin.Context) []string {
	if a.settingSrv == nil {
		return home.DefaultHomeSectionOrder
	}
	raw, err := a.settingSrv.Get(c, home.SettingHomeSectionOrder)
	if err != nil || strings.TrimSpace(raw) == "" {
		return home.DefaultHomeSectionOrder
	}
	var keys []string
	if json.Unmarshal([]byte(raw), &keys) != nil {
		return home.DefaultHomeSectionOrder
	}
	return home.NormalizeHomeSectionOrder(keys)
}

// StoreHomeSectionsOrder persists the drag & drop order of the middle sections.
func (a *AdminHandler) StoreHomeSectionsOrder(c *gin.Context) {
	_ = c.Request.ParseForm()

	var keys []string
	if raw := strings.TrimSpace(c.PostForm("order")); raw != "" {
		_ = json.Unmarshal([]byte(raw), &keys)
	}
	normalized := home.NormalizeHomeSectionOrder(keys)
	data, _ := json.Marshal(normalized)

	if err := a.settingSrv.Set(c, home.SettingHomeSectionOrder, string(data)); err != nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/home-sections")
		return
	}

	sessions.Set(c, "message", "چیدمان صفحهٔ اصلی ذخیره شد")
	c.Redirect(http.StatusFound, "/admins/home-sections")
}
