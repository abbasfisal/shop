package repositories

import (
	"context"
	"shop/domain/entities"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type AttributeRepositoryInterface interface {
	Store(ctx context.Context, attr *entities.Attribute) (*entities.Attribute, error)
	GetByCategory(ctx context.Context, catID int) ([]*entities.Attribute, error)
	GetAll(c *gin.Context) ([]*entities.Attribute, error)
	GetByID(c context.Context, attributeID int) (*entities.Attribute, error)
	Update(c *gin.Context, attributeID int, req *requests.CreateAttributeRequest) error
	// AdminPaginate returns a paginated, searchable/filterable page of
	// attributes for the admin list (q = title search, status = active|inactive|"").
	AdminPaginate(c *gin.Context, q, status string, pg *pagination.Pagination) (pagination.Pagination, error)
	// Delete soft-deletes an attribute.
	Delete(ctx context.Context, attributeID int) error
	// SetActive flips the is_active flag.
	SetActive(ctx context.Context, attributeID int, active bool) error
}
