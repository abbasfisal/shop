package attribute

import (
	"context"
	"shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"

	"github.com/gin-gonic/gin"
)

type AttributeService struct {
	repo repositories.AttributeRepositoryInterface
}

func NewAttributeService(repo repositories.AttributeRepositoryInterface) AttributeServiceInterface {
	return &AttributeService{repo: repo}
}

//-----------------
//>>>> Methods <<<<
//-----------------

func (as AttributeService) Create(ctx context.Context, req *requests.CreateAttributeRequest) (*responses.Attribute, error) {

	attr := entities.Attribute{
		Title:     req.Title,
		Code:      req.NormalizedCode(),
		InputType: req.NormalizedInputType(),
	}

	result, err := as.repo.Store(ctx, &attr)
	if err != nil || result == nil {
		return nil, err
	}
	return responses.ToAttribute(result), nil
}
func (as AttributeService) FetchByCategoryID(ctx context.Context, categoryID int) (*responses.Attributes, error) {
	attributes, err := as.repo.GetByCategory(ctx, categoryID)
	return responses.ToAttributes(attributes), err
}
func (as AttributeService) Index(c *gin.Context) (*responses.Attributes, domain_err.CustomError) {
	attributes, err := as.repo.GetAll(c)
	if err != nil || attributes == nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return responses.ToAttributes(attributes), domain_err.CustomError{}
}
func (as AttributeService) Show(c context.Context, attributeID int) (*responses.Attribute, domain_err.CustomError) {
	att, err := as.repo.GetByID(c, attributeID)
	if err != nil || att == nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return responses.ToAttribute(att), domain_err.CustomError{}
}
func (as AttributeService) Update(c *gin.Context, attributeID int, req *requests.CreateAttributeRequest) domain_err.CustomError {
	err := as.repo.Update(c, attributeID, req)
	if err != nil {
		return domain_err.HandleError(err, domain_err.IDIsNotCorrect)
	}
	return domain_err.CustomError{}
}

// AdminIndex returns a paginated, searchable/filterable page of attributes.
func (as AttributeService) AdminIndex(c *gin.Context, q, status string, pg *pagination.Pagination) (pagination.Pagination, error) {
	return as.repo.AdminPaginate(c, q, status, pg)
}

// Delete soft-deletes an attribute.
func (as AttributeService) Delete(c *gin.Context, attributeID int) error {
	return as.repo.Delete(c, attributeID)
}

// SetActive flips the is_active flag of an attribute.
func (as AttributeService) SetActive(c *gin.Context, attributeID int, active bool) error {
	return as.repo.SetActive(c, attributeID, active)
}
