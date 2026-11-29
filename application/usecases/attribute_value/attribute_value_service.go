package attributeValue

import (
	"context"
	"shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/domain/repositories"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type AttributeValueService struct {
	repo repositories.AttributeValueRepositoryInterface
}

func NewAttributeValueService(repo repositories.AttributeValueRepositoryInterface) AttributeValueServiceInterface {
	return &AttributeValueService{repo: repo}
}

//-------------------------
//>>>>>>>> Methods <<<<<<<<
//-------------------------

func (av *AttributeValueService) Create(ctx context.Context, req *requests.CreateAttributeValueRequest) (*responses.AttributeValue, domain_err.CustomError) {

	newAttrValue, err := av.repo.Store(ctx, req)

	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}

	return responses.ToAttributeValue(newAttrValue), domain_err.CustomError{}
}

// IndexAttribute get attributes by its attribute-values relation
func (av *AttributeValueService) IndexAttribute(c *gin.Context) (*responses.Attributes, domain_err.CustomError) {
	attributes, err := av.repo.GetAllAttribute(c)
	if err != nil || attributes == nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return responses.ToAttributes(attributes), domain_err.CustomError{}
}
func (av *AttributeValueService) Show(c *gin.Context, attributeValueID int) (*responses.AttributeValue, domain_err.CustomError) {
	attValue, err := av.repo.Find(c, attributeValueID)
	if err != nil || attValue == nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}

	return responses.ToAttributeValue(attValue), domain_err.CustomError{}
}
func (av *AttributeValueService) Update(c *gin.Context, attributeValueID int, req *requests.UpdateAttributeValueRequest) domain_err.CustomError {
	_, err := av.repo.Update(c, attributeValueID, req)

	if err != nil {
		return domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return domain_err.CustomError{}

}

// AdminIndex returns a paginated, searchable/filterable page of values.
func (av *AttributeValueService) AdminIndex(c *gin.Context, q, status string, attributeID uint, pg *pagination.Pagination) (pagination.Pagination, error) {
	return av.repo.AdminPaginate(c, q, status, attributeID, pg)
}

// Delete soft-deletes an attribute value.
func (av *AttributeValueService) Delete(c *gin.Context, attributeValueID int) error {
	return av.repo.Delete(c, attributeValueID)
}

// SetActive flips the is_active flag of an attribute value.
func (av *AttributeValueService) SetActive(c *gin.Context, attributeValueID int, active bool) error {
	return av.repo.SetActive(c, attributeValueID, active)
}
