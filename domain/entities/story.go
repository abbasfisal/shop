package entities

import (
	"time"

	"gorm.io/gorm"
)

// Story is one managed «استوری» circle on the storefront home. It ties one or
// more products (their images + titles are reused) to an optional video link
// (e.g. Aparat/YouTube), an optional display window and an active flag. Rows
// are ordered by SortOrder; the storefront only shows the active ones that are
// inside their [starts_at, ends_at] window right now.
type Story struct {
	gorm.Model
	// Title is an optional override; empty → the first product title is shown.
	Title    string
	VideoURL string
	StartsAt *time.Time `gorm:"type:date"`
	EndsAt   *time.Time `gorm:"type:date"`
	// no `default` tag on Status on purpose: GORM replaces a struct zero value
	// carrying a default tag on Create, turning غیرفعال into فعال.
	Status    bool
	SortOrder int `gorm:"default:0"`

	Products []*StoryProduct `gorm:"foreignKey:StoryID"`
}

// IsActiveAt is the visibility rule shared by the storefront feed: switched on
// and inside the optional window (both bounds inclusive).
func (s *Story) IsActiveAt(now time.Time) bool {
	if s == nil || !s.Status {
		return false
	}
	if s.StartsAt != nil && now.Before(startOfDay(*s.StartsAt)) {
		return false
	}
	if s.EndsAt != nil && !now.Before(startOfDay(*s.EndsAt).AddDate(0, 0, 1)) {
		// ends_at is inclusive
		return false
	}
	return true
}

// EffectiveTitle returns the custom title, falling back to the first product's
// title (empty when there is no product).
func (s *Story) EffectiveTitle() string {
	if s == nil {
		return ""
	}
	if s.Title != "" {
		return s.Title
	}
	for _, sp := range s.Products {
		if sp != nil && sp.Product.ID != 0 {
			return sp.Product.Title
		}
	}
	return ""
}
