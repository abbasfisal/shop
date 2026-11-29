package attribute

import (
	"context"
	"shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type AttributeServiceInterface interface {
	Create(ctx context.Context, req *requests.CreateAttributeRequest) (*responses.Attribute, error)
	FetchByCategoryID(ctx context.Context, categoryID int) (*responses.Attributes, error)
	Index(c *gin.Context) (*responses.Attributes, domain_err.CustomError)
	Show(c context.Context, attributeID int) (*responses.Attribute, domain_err.CustomError)
	Update(c *gin.Context, attributeID int, req *requests.CreateAttributeRequest) domain_err.CustomError
	// AdminIndex returns a paginated, searchable/filterable page for the admin list.
	AdminIndex(c *gin.Context, q, status string, pg *pagination.Pagination) (pagination.Pagination, error)
	// Delete soft-deletes an attribute.
	Delete(c *gin.Context, attributeID int) error
	// SetActive flips the is_active flag.
	SetActive(c *gin.Context, attributeID int, active bool) error
}
