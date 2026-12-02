package requests

import (
	"net/url"
	"strings"

	"shop/domain/entities"
)

// CreateStoryRequest is the storefront «استوری» form (create + edit).
// ProductIDs stays a slice of strings so "missing/invalid" is distinguishable
// during validation.
type CreateStoryRequest struct {
	Title      string   `form:"title"`
	VideoURL   string   `form:"video_url"`
	ProductIDs []string `form:"products[]"`
	Status     string   `form:"status"` // "1" = فعال, "0" = غیرفعال
	StartsAt   string   `form:"starts_at"`
	EndsAt     string   `form:"ends_at"`
	SortOrder  int      `form:"sort_order"`
}

// ValidateStoryForm returns Persian validation messages keyed the way the form
// reads them ({{.ERRORS.<key>}}).
func ValidateStoryForm(form url.Values) map[string]string {
	errs := map[string]string{}

	video := strings.TrimSpace(form.Get("video_url"))
	if video == "" {
		errs["video_url"] = "لینک ویدیو الزامی است."
	} else if !ValidVideoURL(video) {
		errs["video_url"] = "لینک ویدیو باید یک نشانی معتبر http/https باشد."
	}

	ids := form["products[]"]
	clean := make([]string, 0, len(ids))
	for _, raw := range ids {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if !Numeric(raw) || parseUint(raw) == 0 {
			errs["products"] = "محصول انتخاب‌شده نامعتبر است."
			continue
		}
		clean = append(clean, raw)
	}
	if len(clean) == 0 && errs["products"] == "" {
		errs["products"] = "حداقل یک محصول باید انتخاب شود."
	}

	if status := strings.TrimSpace(form.Get("status")); status != "0" && status != "1" {
		errs["status"] = "وضعیت استوری نامعتبر است."
	}

	if v := strings.TrimSpace(form.Get("starts_at")); v != "" && parseDate(v) == nil {
		errs["starts_at"] = "تاریخ شروع معتبر نیست."
	}
	if v := strings.TrimSpace(form.Get("ends_at")); v != "" && parseDate(v) == nil {
		errs["ends_at"] = "تاریخ پایان معتبر نیست."
	}
	if start, end := strings.TrimSpace(form.Get("starts_at")), strings.TrimSpace(form.Get("ends_at")); start != "" && end != "" {
		s, e := parseDate(start), parseDate(end)
		if s != nil && e != nil && e.Before(*s) {
			errs["ends_at"] = "تاریخ پایان نمی‌تواند قبل از تاریخ شروع باشد."
		}
	}

	if v := strings.TrimSpace(form.Get("sort_order")); v != "" && !Numeric(v) {
		errs["sort_order"] = "ترتیب نمایش باید عددی باشد."
	}

	return errs
}

// ValidVideoURL reports whether raw is an http(s) URL (Aparat, YouTube, …).
func ValidVideoURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// ToStory maps a validated request onto the entity (products are attached
// separately by the service from ProductIDList).
func (r *CreateStoryRequest) ToStory() *entities.Story {
	startsAt, endsAt := parseDate(r.StartsAt), parseDate(r.EndsAt)
	return &entities.Story{
		Title:     strings.TrimSpace(r.Title),
		VideoURL:  strings.TrimSpace(r.VideoURL),
		Status:    strings.TrimSpace(r.Status) == "1",
		StartsAt:  startsAt,
		EndsAt:    endsAt,
		SortOrder: r.SortOrder,
	}
}

// ProductIDList parses the posted product ids (order preserved, deduped).
func (r *CreateStoryRequest) ProductIDList() []uint {
	seen := map[uint]bool{}
	out := make([]uint, 0, len(r.ProductIDs))
	for _, raw := range r.ProductIDs {
		id := parseUint(strings.TrimSpace(raw))
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
