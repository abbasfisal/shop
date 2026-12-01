package entities

import "time"

// SearchQuery is one recorded storefront search term. It powers the admin
// «کلمات جستجوی کاربران» report (most-searched terms) and can later feed
// zero-result analytics.
type SearchQuery struct {
	ID          uint      `gorm:"primaryKey"`
	Term        string    `gorm:"not null"`
	CustomerID  *uint     // nil for anonymous visitors
	Source      string    `gorm:"not null;default:web"` // web | typesense
	ResultCount int       `gorm:"not null;default:0"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
}

// TopSearchTerm is one aggregated row of the search report.
type TopSearchTerm struct {
	Term  string `gorm:"column:term"`
	Count int    `gorm:"column:count"`
}
