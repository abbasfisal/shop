package story

import (
	"context"
	"time"

	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type StoryService struct {
	repo repositories.StoryRepositoryInterface
}

func NewStoryService(repo repositories.StoryRepositoryInterface) *StoryService {
	return &StoryService{repo: repo}
}

// AdminIndex returns a paginated, searchable/filterable page of stories.
func (s *StoryService) AdminIndex(c *gin.Context, q, status string, pg *pagination.Pagination) (pagination.Pagination, error) {
	return s.repo.AdminPaginate(c, q, status, pg)
}

// Show loads one story (admin edit form / storefront viewer).
func (s *StoryService) Show(c *gin.Context, id uint) (*entities.Story, error) {
	return s.repo.FindByID(c, id)
}

// Store creates a story row and attaches the given products.
func (s *StoryService) Store(c *gin.Context, story *entities.Story, productIDs []uint) (*entities.Story, error) {
	return s.repo.Store(c, story, productIDs)
}

// Update rewrites a story row and replaces its attached products.
func (s *StoryService) Update(c *gin.Context, id uint, story *entities.Story, productIDs []uint) error {
	return s.repo.Update(c, id, story, productIDs)
}

// Delete soft-deletes a story.
func (s *StoryService) Delete(c *gin.Context, id uint) error {
	return s.repo.Delete(c, id)
}

// SetStatus flips a story between فعال / غیرفعال.
func (s *StoryService) SetStatus(c *gin.Context, id uint, status bool) error {
	return s.repo.SetStatus(c, id, status)
}

// Active is the storefront feed (on + inside the window), ordered by sort_order.
func (s *StoryService) Active(ctx context.Context) ([]*entities.Story, error) {
	return s.repo.GetActive(ctx, time.Now())
}
