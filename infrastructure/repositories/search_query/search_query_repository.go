package searchquery

import (
	"strings"

	"shop/domain/entities"
	"shop/domain/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SearchQueryRepository struct {
	db *gorm.DB
}

func NewSearchQueryRepository(db *gorm.DB) repositories.SearchQueryRepositoryInterface {
	return &SearchQueryRepository{db: db}
}

// Record stores one search term. Empty / whitespace-only terms are ignored.
func (r *SearchQueryRepository) Record(c *gin.Context, term string, customerID uint, source string, resultCount int) error {
	term = strings.TrimSpace(term)
	if term == "" {
		return nil
	}
	if source == "" {
		source = "web"
	}
	row := entities.SearchQuery{
		Term:        term,
		Source:      source,
		ResultCount: resultCount,
	}
	if customerID > 0 {
		id := customerID
		row.CustomerID = &id
	}
	return r.db.WithContext(c).Create(&row).Error
}

// TopTerms aggregates the most-searched terms (case-insensitive grouping).
func (r *SearchQueryRepository) TopTerms(c *gin.Context, limit int) ([]entities.TopSearchTerm, error) {
	if limit < 1 {
		limit = 10
	}
	var out []entities.TopSearchTerm
	err := r.db.WithContext(c).
		Model(&entities.SearchQuery{}).
		Select("LOWER(term) AS term, COUNT(*) AS count").
		Where("term <> ''").
		Group("LOWER(term)").
		Order("count DESC").
		Limit(limit).
		Scan(&out).Error
	return out, err
}
