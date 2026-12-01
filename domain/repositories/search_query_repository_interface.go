package repositories

import (
	"shop/domain/entities"

	"github.com/gin-gonic/gin"
)

// SearchQueryRepositoryInterface records storefront searches and feeds the
// admin «کلمات جستجوی کاربران» report.
type SearchQueryRepositoryInterface interface {
	// Record stores one search term (anonymous when customerID is 0).
	Record(c *gin.Context, term string, customerID uint, source string, resultCount int) error
	// TopTerms returns the most-searched terms (aggregated, case-insensitive).
	TopTerms(c *gin.Context, limit int) ([]entities.TopSearchTerm, error)
}
