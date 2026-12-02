package entities

import "time"

// StoryProduct is one product attached to a story (the draggable rail at the
// bottom of the story-mode viewer). Ordered by SortOrder.
//
// It intentionally does NOT embed gorm.Model (no soft delete): the join rows
// are hard-deleted and the table has no deleted_at column.
type StoryProduct struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	StoryID   uint
	ProductID uint
	SortOrder int `gorm:"default:0"`

	Product Product `gorm:"foreignKey:ProductID"`
}
