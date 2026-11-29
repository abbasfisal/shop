package repositories

import (
	"context"
	"shop/domain/entities"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type AttributeValueRepositoryInterface interface {
	// Store builds the entity from the admin form (color hex lands in Meta
	// only when the parent attribute is a color attribute).
	Store(ctx context.Context, req *requests.CreateAttributeValueRequest) (*entities.AttributeValue, error)
	GetAllAttribute(c *gin.Context) ([]*entities.Attribute, error)
	Find(c *gin.Context, attributeValueID int) (*entities.AttributeValue, error)
	Update(c *gin.Context, attributeValueID int, req *requests.UpdateAttributeValueRequest) (*entities.AttributeValue, error)
	// AdminPaginate returns a paginated, searchable/filterable page of values
	// (q = value search, status = active|inactive|"", attributeID = 0 means all).
	AdminPaginate(c *gin.Context, q, status string, attributeID uint, pg *pagination.Pagination) (pagination.Pagination, error)
	// Delete soft-deletes an attribute value.
	Delete(ctx context.Context, attributeValueID int) error
	// SetActive flips the is_active flag.
	SetActive(ctx context.Context, attributeValueID int, active bool) error
}
