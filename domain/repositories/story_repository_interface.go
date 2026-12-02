package repositories

import (
	"context"
	"time"

	"shop/domain/entities"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

// StoryRepositoryInterface manages the storefront «استوری» rows.
type StoryRepositoryInterface interface {
	// AdminPaginate returns a paginated, searchable/filterable page for the
	// admin list. q matches the story title, the video URL or any linked
	// product title; status is "active" / "inactive" / "" (all).
	AdminPaginate(c *gin.Context, q, status string, pg *pagination.Pagination) (pagination.Pagination, error)
	FindByID(c *gin.Context, id uint) (*entities.Story, error)
	// Store creates a story and attaches the given products (ordered).
	Store(c *gin.Context, story *entities.Story, productIDs []uint) (*entities.Story, error)
	// Update rewrites a story and replaces its attached products.
	Update(c *gin.Context, id uint, story *entities.Story, productIDs []uint) error
	Delete(c *gin.Context, id uint) error
	SetStatus(c *gin.Context, id uint, status bool) error
	// GetActive returns the stories that are on and inside their window —
	// the storefront feed (products + images preloaded).
	GetActive(ctx context.Context, now time.Time) ([]*entities.Story, error)
}
