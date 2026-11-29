package homeCategory

import (
	"shop/domain/entities"
	"shop/domain/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HomeCategoryRepository struct {
	db *gorm.DB
}

func NewHomeCategoryRepository(db *gorm.DB) repositories.HomeCategoryRepositoryInterface {
	return &HomeCategoryRepository{db: db}
}

// GetAll returns the curated categories (with their category) ordered by
// sort_order.
func (r *HomeCategoryRepository) GetAll(c *gin.Context) ([]*entities.HomeCategory, error) {
	var items []*entities.HomeCategory
	err := r.db.WithContext(c).
		Preload("Category").
		Order("sort_order ASC, id ASC").
		Find(&items).Error
	return items, err
}

// Replace overwrites the curated set in one transaction (order = slice order).
// It hard-deletes the old rows: a soft delete would keep the UNIQUE(category_id)
// index entries and make re-inserting the same category fail.
func (r *HomeCategoryRepository) Replace(c *gin.Context, categoryIDs []uint) error {
	return r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("1 = 1").Delete(&entities.HomeCategory{}).Error; err != nil {
			return err
		}
		for i, id := range categoryIDs {
			if id == 0 {
				continue
			}
			item := entities.HomeCategory{CategoryID: id, SortOrder: i}
			// Omit the Category association: Create would otherwise try to
			// upsert the zero-valued Category (empty slug / NOT NULL).
			if err := tx.Omit("Category").Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
