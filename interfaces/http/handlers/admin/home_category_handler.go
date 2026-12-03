package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"shop/domain/domain_err"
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

// IndexHomeSections renders a simple visual mockup of the homepage: every
// section as a card with a «مدیریت» button that jumps to its admin page.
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

	response.Render(c, http.StatusOK, "admin_index_home_sections", gin.H{
		"TITLE":    "نمای کلی بخش‌های صفحه اصلی",
		"SECTIONS": sections,
	})
}
