package story

import (
	"context"
	"strings"
	"time"

	"shop/application/dto/admin"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/pkg/logging"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type StoryRepository struct {
	db *gorm.DB
}

func NewStoryRepository(db *gorm.DB) repositories.StoryRepositoryInterface {
	return &StoryRepository{db: db}
}

// AdminPaginate returns a paginated, searchable/filterable page of stories for
// the admin list. The search uses a sub-query over story_products/products so a
// story is not duplicated when it has several products.
func (r *StoryRepository) AdminPaginate(c *gin.Context, q, status string, pg *pagination.Pagination) (pagination.Pagination, error) {
	base := r.db.WithContext(c).Model(&entities.Story{})

	if q = strings.TrimSpace(q); q != "" {
		like := "%" + q + "%"
		base = base.Where(
			"stories.title ILIKE ? OR stories.video_url ILIKE ? OR stories.id IN (?)",
			like, like,
			r.db.Model(&entities.StoryProduct{}).
				Select("story_id").
				Where("product_id IN (?)", r.db.Model(&entities.Product{}).Select("id").Where("title ILIKE ?", like)),
		)
	}
	switch status {
	case "active":
		base = base.Where("stories.status = ?", true)
	case "inactive":
		base = base.Where("stories.status = ?", false)
	}

	pg.Sort = "stories.sort_order ASC, stories.id DESC"

	query, ok := pagination.PaginateFiltered(c, base, &entities.Story{}, pg, "page")
	if !ok {
		return *pg, nil
	}

	var stories []*entities.Story
	if err := query.
		Preload("Products").
		Preload("Products.Product").
		Preload("Products.Product.ProductImages").
		Find(&stories).Error; err != nil {
		return *pg, err
	}

	pg.Rows = responses.ToStories(stories)
	return *pg, nil
}

func (r *StoryRepository) FindByID(c *gin.Context, id uint) (*entities.Story, error) {
	var story entities.Story
	if err := r.db.WithContext(c).
		Preload("Products").
		Preload("Products.Product").
		Preload("Products.Product.ProductImages").
		First(&story, id).Error; err != nil {
		return nil, err
	}
	return &story, nil
}

// Store creates a story and its product links in one transaction.
func (r *StoryRepository) Store(c *gin.Context, story *entities.Story, productIDs []uint) (*entities.Story, error) {
	err := r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(story).Error; err != nil {
			return err
		}
		return replaceStoryProducts(tx, story.ID, productIDs)
	})
	if err != nil {
		logging.Log.WithError(err).WithFields(logrus.Fields{"method": "Store", "file": "story_repository"})
		return nil, err
	}
	return story, nil
}

// Update rewrites the story columns and replaces its product links.
func (r *StoryRepository) Update(c *gin.Context, id uint, story *entities.Story, productIDs []uint) error {
	err := r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entities.Story{}).Where("id = ?", id).Updates(map[string]interface{}{
			"title":      story.Title,
			"video_url":  story.VideoURL,
			"starts_at":  story.StartsAt,
			"ends_at":    story.EndsAt,
			"status":     story.Status,
			"sort_order": story.SortOrder,
		}).Error; err != nil {
			return err
		}
		return replaceStoryProducts(tx, id, productIDs)
	})
	if err != nil {
		logging.Log.WithError(err).WithFields(logrus.Fields{"method": "Update", "file": "story_repository"})
	}
	return err
}

// replaceStoryProducts deletes the current links and inserts the new ordered set.
func replaceStoryProducts(tx *gorm.DB, storyID uint, productIDs []uint) error {
	if err := tx.Where("story_id = ?", storyID).Delete(&entities.StoryProduct{}).Error; err != nil {
		return err
	}
	for i, pid := range productIDs {
		if pid == 0 {
			continue
		}
		sp := entities.StoryProduct{StoryID: storyID, ProductID: pid, SortOrder: i}
		if err := tx.Create(&sp).Error; err != nil {
			return err
		}
	}
	return nil
}

// Delete soft-deletes one story (its product links are removed too).
func (r *StoryRepository) Delete(c *gin.Context, id uint) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("story_id = ?", id).Delete(&entities.StoryProduct{}).Error; err != nil {
			return err
		}
		return tx.Delete(&entities.Story{}, id).Error
	})
}

// SetStatus flips the active flag of one story.
func (r *StoryRepository) SetStatus(c *gin.Context, id uint, status bool) error {
	return r.db.WithContext(c).
		Model(&entities.Story{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// GetActive is the storefront feed: active stories inside their window, ordered
// by sort_order. Products (and their images) are preloaded so the home strip
// and the viewer can render the draggable product rail.
func (r *StoryRepository) GetActive(ctx context.Context, now time.Time) ([]*entities.Story, error) {
	today := now.Format("2006-01-02")
	var stories []*entities.Story
	err := r.db.WithContext(ctx).
		Where("status = TRUE").
		Where("(starts_at IS NULL OR starts_at <= ?)", today).
		Where("(ends_at IS NULL OR ends_at >= ?)", today).
		Preload("Products").
		Preload("Products.Product").
		Preload("Products.Product.ProductImages").
		Order("sort_order ASC, id ASC").
		Find(&stories).Error
	if err != nil {
		logging.Log.WithError(err).WithFields(logrus.Fields{"method": "GetActive", "file": "story_repository"})
		return nil, err
	}
	return stories, nil
}
