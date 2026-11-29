package attributeValue

import (
	"context"

	"shop/application/dto/admin"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type AttributeValueRepository struct {
	db *gorm.DB
}

func NewAttributeRepository(db *gorm.DB) repositories.AttributeValueRepositoryInterface {
	return &AttributeValueRepository{db: db}
}

func (ar *AttributeValueRepository) Store(ctx context.Context, req *requests.CreateAttributeValueRequest) (*entities.AttributeValue, error) {
	var attribute entities.Attribute
	err := ar.db.WithContext(ctx).First(&attribute, req.AttributeID).Error
	if err != nil {
		return nil, err
	}

	attr := &entities.AttributeValue{
		AttributeID:    req.AttributeID,
		AttributeTitle: attribute.Title,
		Value:          strings.TrimSpace(req.Value),
	}
	if attribute.IsColor() {
		if hex := strings.TrimSpace(req.ColorHex); entities.ValidHexColor(hex) {
			attr.SetColorHex(hex)
		}
	}

	if attErr := ar.db.Create(&attr).Error; attErr != nil {
		return nil, attErr
	}
	return attr, nil
}

func (ar *AttributeValueRepository) GetAllAttribute(c *gin.Context) ([]*entities.Attribute, error) {
	var attributes []*entities.Attribute
	err := ar.db.WithContext(c).Preload("AttributeValues").Find(&attributes).Error
	return attributes, err
}

func (ar *AttributeValueRepository) Find(c *gin.Context, attributeValueID int) (*entities.AttributeValue, error) {
	var attValue entities.AttributeValue
	err := ar.db.WithContext(c).Preload("Attribute").First(&attValue, attributeValueID).Error

	return &attValue, err
}

func (ar *AttributeValueRepository) Update(c *gin.Context, attributeValueID int, req *requests.UpdateAttributeValueRequest) (*entities.AttributeValue, error) {
	var attributeValue entities.AttributeValue

	err := ar.db.WithContext(c).Preload("Attribute").First(&attributeValue, attributeValueID).Error
	if err != nil {
		return nil, err
	}

	meta := attributeValue.Meta
	if attributeValue.Attribute.IsColor() {
		if hex := strings.TrimSpace(req.ColorHex); entities.ValidHexColor(hex) {
			fresh := &entities.AttributeValue{}
			fresh.SetColorHex(hex)
			meta = fresh.Meta
		}
	} else {
		// a value moved off a color attribute must not keep a stale hex
		meta = datatypes.JSON([]byte("{}"))
	}

	updateErr := ar.db.
		Model(&attributeValue).
		Update("attribute_id", req.AttributeID).
		Update("attribute_title", attributeValue.Attribute.Title).
		Update("value", strings.TrimSpace(req.Value)).
		Update("meta", meta).
		Error

	if updateErr != nil {
		return nil, updateErr
	}

	return &attributeValue, nil
}

// AdminPaginate returns a paginated, searchable/filterable page of values for
// the admin list. q matches the value (case-insensitive), status is one of
// "active" / "inactive" / "" (all), attributeID = 0 means every attribute.
func (ar *AttributeValueRepository) AdminPaginate(c *gin.Context, q, status string, attributeID uint, pg *pagination.Pagination) (pagination.Pagination, error) {
	base := ar.db.WithContext(c).Model(&entities.AttributeValue{})
	if q = strings.TrimSpace(q); q != "" {
		base = base.Where("value ILIKE ?", "%"+q+"%")
	}
	switch status {
	case "active":
		base = base.Where("is_active = ?", true)
	case "inactive":
		base = base.Where("is_active = ?", false)
	}
	if attributeID > 0 {
		base = base.Where("attribute_id = ?", attributeID)
	}
	pg.Sort = "attribute_id ASC, sort_order ASC, id ASC"

	query, ok := pagination.PaginateFiltered(c, base, &entities.AttributeValue{}, pg, "vpage")
	if !ok {
		return *pg, nil
	}

	var values []*entities.AttributeValue
	if err := query.Preload("Attribute").Find(&values).Error; err != nil {
		return *pg, err
	}

	pg.Rows = responses.ToAttributeValues(values)
	return *pg, nil
}

// Delete soft-deletes an attribute value.
func (ar *AttributeValueRepository) Delete(ctx context.Context, attributeValueID int) error {
	return ar.db.WithContext(ctx).Delete(&entities.AttributeValue{}, attributeValueID).Error
}

// SetActive flips the is_active flag of an attribute value.
func (ar *AttributeValueRepository) SetActive(ctx context.Context, attributeValueID int, active bool) error {
	return ar.db.WithContext(ctx).
		Model(&entities.AttributeValue{}).
		Where("id = ?", attributeValueID).
		Update("is_active", active).Error
}
