package homeCategory

import (
	"shop/domain/entities"
	"shop/domain/repositories"

	"github.com/gin-gonic/gin"
)

type HomeCategoryService struct {
	repo repositories.HomeCategoryRepositoryInterface
}

func NewHomeCategoryService(repo repositories.HomeCategoryRepositoryInterface) *HomeCategoryService {
	return &HomeCategoryService{repo: repo}
}

// Index returns the curated homepage categories.
func (s *HomeCategoryService) Index(c *gin.Context) ([]*entities.HomeCategory, error) {
	return s.repo.GetAll(c)
}

// Replace overwrites the curated set (order = slice order).
func (s *HomeCategoryService) Replace(c *gin.Context, categoryIDs []uint) error {
	return s.repo.Replace(c, categoryIDs)
}
