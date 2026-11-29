package attributeValue

import (
	"context"
	"shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type AttributeValueServiceInterface interface {
	Create(ctx context.Context, req *requests.CreateAttributeValueRequest) (*responses.AttributeValue, domain_err.CustomError)
	IndexAttribute(c *gin.Context) (*responses.Attributes, domain_err.CustomError)
	Show(c *gin.Context, attributeValueID int) (*responses.AttributeValue, domain_err.CustomError)
	Update(c *gin.Context, attributeValueID int, req *requests.UpdateAttributeValueRequest) domain_err.CustomError
	// AdminIndex returns a paginated, searchable/filterable page of values.
	AdminIndex(c *gin.Context, q, status string, attributeID uint, pg *pagination.Pagination) (pagination.Pagination, error)
	// Delete soft-deletes an attribute value.
	Delete(c *gin.Context, attributeValueID int) error
	// SetActive flips the is_active flag.
	SetActive(c *gin.Context, attributeValueID int, active bool) error
}
