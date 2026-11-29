package entities

import "time"

// HomeCategory is one curated category shown in the homepage
// «خرید بر اساس دسته‌بندی» circles, ordered by SortOrder. When no rows exist
// the homepage falls back to active categories that have an image.
//
// It intentionally does NOT embed gorm.Model (no soft delete): the curated set
// is replaced as a whole (hard delete + insert), and the table has no
// deleted_at column.
type HomeCategory struct {
	ID         uint `gorm:"primaryKey"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	CategoryID uint `gorm:"uniqueIndex"`
	SortOrder  int  `gorm:"default:0"`

	Category Category `gorm:"foreignKey:CategoryID"`
}
