package responses

import (
	"shop/domain/entities"
	"strings"
)

// مسیر سلسله‌مراتبی دسته‌بندی‌ها: «ریشه › فرزند › نوه»
const categoryPathSeparator = " › "

type Category struct {
	ID           uint
	ParentID     *uint
	UintParentID uint //  این فیلد رو برای این اضافه کردیم که درد حالت مقایسه در صفحه اچ تی ام ال به مشکل نخوریم (در قسمت ؛سطح؛) چون اشاره گر با متغیری که اشاره گر نیست قابل مقایسه نیست :)
	Priority     *uint
	Title        string
	Slug         string
	Image        string
	Status       bool

	// ── اطلاعات سلسله‌مراتبی ──
	// این فیلدها فقط داخل ToCategories پر می‌شوند (ToCategory تکی آن‌ها را صفر نگه می‌دارد).
	Depth         int    // تعداد لایه‌ زیر ریشه (۰ یعنی دستهٔ اصلی/ریشه)
	ParentTitle   string // عنوان والد مستقیم (برای دستهٔ ریشه خالی می‌ماند)
	Path          string // مسیر کامل شامل خود دسته: «الکترونیک › موبایل»
	IndentedTitle string // عنوان با تورفتگی لاتین برای لیست‌های <select>
	ChildrenCount int    // تعداد زیرمجموعهٔ مستقیم
}

type Categories struct {
	Data []Category
}

func ToCategory(category *entities.Category) *Category {

	// read UintParentID doc ☝
	var parentID uint
	if category.ParentID != nil {
		parentID = *category.ParentID
	} else {
		parentID = 0 // مقدار پیش‌فرض
	}

	return &Category{
		ID:           category.ID,
		ParentID:     category.ParentID,
		UintParentID: parentID,
		Priority:     category.Priority,
		Title:        category.Title,
		Slug:         category.Slug,
		Image:        category.Image,
		Status:       category.Status,
	}
}

func ToCategories(categories []*entities.Category) *Categories {

	if categories == nil {
		return nil
	}

	byID := make(map[uint]*entities.Category, len(categories))
	for _, cat := range categories {
		if cat != nil {
			byID[cat.ID] = cat
		}
	}

	// فرزندانی که والدشان داخل همین لیست هست + ریشه‌ها
	children := make(map[uint][]*entities.Category, len(categories))
	roots := make([]*entities.Category, 0, len(categories))
	for _, cat := range categories {
		if cat == nil {
			continue
		}
		if cat.ParentID != nil {
			if _, ok := byID[*cat.ParentID]; ok {
				children[*cat.ParentID] = append(children[*cat.ParentID], cat)
				continue
			}
		}
		roots = append(roots, cat)
	}

	// مرتب‌سازی سلسله‌مراتبی: هر ریشه، بلافاصله زیرمجموعه‌هایش (به همان ترتیب ورودی)
	ordered := make([]*entities.Category, 0, len(categories))
	visited := make(map[uint]bool, len(categories))
	var walk func(*entities.Category)
	walk = func(cat *entities.Category) {
		if cat == nil || visited[cat.ID] {
			return
		}
		visited[cat.ID] = true
		ordered = append(ordered, cat)
		for _, child := range children[cat.ID] {
			walk(child)
		}
	}
	for _, root := range roots {
		walk(root)
	}
	// داده‌های یتیم یا چرخه‌ای (والد حذف‌شده / parent_id که به خودش برمی‌گردد)
	for _, cat := range categories {
		walk(cat)
	}

	response := Categories{
		Data: make([]Category, 0, len(ordered)),
	}

	for _, cat := range ordered {
		item := ToCategory(cat)
		item.Depth, item.Path, item.ParentTitle = categoryHierarchy(cat, byID)
		item.IndentedTitle = strings.Repeat("\u00a0\u00a0\u00a0", item.Depth) + cat.Title
		item.ChildrenCount = len(children[cat.ID])
		response.Data = append(response.Data, *item)
	}

	return &response
}

// categoryHierarchy برای یک دسته، عمق / مسیر کامل / عنوان والد را حساب می‌کند.
// در برابر چرخه (A›B›A) و والد غایب از لیست محافظت شده است.
func categoryHierarchy(cat *entities.Category, byID map[uint]*entities.Category) (depth int, path string, parentTitle string) {

	selfTitle := cat.Title

	// ancestors صعودی: والد، نوه، … (خودِ دسته داخل آن نیست)
	ancestors := make([]*entities.Category, 0, 4)
	seen := map[uint]bool{cat.ID: true}
	current := cat
	for current.ParentID != nil {
		parent, ok := byID[*current.ParentID]
		if !ok || seen[parent.ID] {
			break
		}
		seen[parent.ID] = true
		ancestors = append(ancestors, parent)
		current = parent
	}

	titles := make([]string, 0, len(ancestors)+1)
	for i := len(ancestors) - 1; i >= 0; i-- {
		titles = append(titles, ancestors[i].Title)
	}
	titles = append(titles, selfTitle) // خودِ دسته در انتها

	if len(ancestors) > 0 {
		parentTitle = ancestors[0].Title
	}

	return len(ancestors), strings.Join(titles, categoryPathSeparator), parentTitle
}
