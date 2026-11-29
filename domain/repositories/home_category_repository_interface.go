package repositories

import (
	"shop/domain/entities"

	"github.com/gin-gonic/gin"
)

// HomeCategoryRepositoryInterface manages the curated homepage category list.
type HomeCategoryRepositoryInterface interface {
	// GetAll returns the curated categories ordered by sort_order.
	GetAll(c *gin.Context) ([]*entities.HomeCategory, error)
	// Replace overwrites the whole curated set with the given category ids
	// (order = slice order).
	Replace(c *gin.Context, categoryIDs []uint) error
}
