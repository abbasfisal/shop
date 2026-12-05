package attribute

import (
	"context"
	"shop/application/dto/admin"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AttributeRepository struct {
	db *gorm.DB
}

func NewAttributeRepository(db *gorm.DB) repositories.AttributeRepositoryInterface {
	return &AttributeRepository{db: db}
}

//------------------
//>>>>> Methods <<<<
//------------------

func (ar *AttributeRepository) Store(ctx context.Context, attr *entities.Attribute) (*entities.Attribute, error) {
	err := ar.db.WithContext(ctx).Create(&attr).Error
	return attr, err
}

// GetByCategory is kept for the legacy AJAX route
// (/admins/get-attributes/:catID): attributes are no longer category scoped,
// so it returns every attribute with its values (sorted like the Laravel model).
func (ar *AttributeRepository) GetByCategory(ctx context.Context, catID int) ([]*entities.Attribute, error) {
	return ar.getAll(ctx)
}
func (ar *AttributeRepository) GetAll(c *gin.Context) ([]*entities.Attribute, error) {
	return ar.getAll(c)
}

// getAll loads attributes with values (ordered by sort_order) — required by
// the product create/edit combination builder.
func (ar *AttributeRepository) getAll(ctx context.Context) ([]*entities.Attribute, error) {
	var attributes []*entities.Attribute
	err := ar.db.WithContext(ctx).
		Preload("AttributeValues", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Order("sort_order ASC, id ASC").
		Find(&attributes).Error
	return attributes, err
}
func (ar *AttributeRepository) GetByID(c context.Context, attributeID int) (*entities.Attribute, error) {
	var att entities.Attribute
	err := ar.db.WithContext(c).Preload("AttributeValues").First(&att, attributeID).Error
	return &att, err
}
func (ar *AttributeRepository) Update(c *gin.Context, attributeID int, req *requests.CreateAttributeRequest) error {
	var att entities.Attribute
	err := ar.db.First(&att, attributeID).Error
	if err != nil {
		return err
	}

	updates := map[string]interface{}{
		"title":      strings.TrimSpace(req.Title),
		"input_type": req.NormalizedInputType(),
	}
	// code is a stable, unique key — only overwrite it when the admin
	// actually posted a non-empty value (blank keeps the existing code).
	if code := req.NormalizedCode(); code != "" {
		updates["code"] = code
	}

	return ar.db.Model(&att).Updates(updates).Error
}

// AdminPaginate returns a paginated, searchable/filterable page of attributes
// for the admin list. q matches the title (case-insensitive), status is one of
// "active" / "inactive" / "" (all).
func (ar *AttributeRepository) AdminPaginate(c *gin.Context, q, status string, pg *pagination.Pagination) (pagination.Pagination, error) {
	base := ar.db.WithContext(c).Model(&entities.Attribute{})
	if q = strings.TrimSpace(q); q != "" {
		base = base.Where("title ILIKE ?", "%"+q+"%")
	}
	switch status {
	case "active":
		base = base.Where("is_active = ?", true)
	case "inactive":
		base = base.Where("is_active = ?", false)
	}
	pg.Sort = "sort_order ASC, id ASC"

	query, ok := pagination.PaginateFiltered(c, base, &entities.Attribute{}, pg, "page")
	if !ok {
		return *pg, nil
	}

	var attributes []*entities.Attribute
	err := query.
		Preload("AttributeValues", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC, id ASC")
		}).
		Find(&attributes).Error
	if err != nil {
		return *pg, err
	}

	pg.Rows = responses.ToAttributes(attributes)
	return *pg, nil
}

// Delete soft-deletes an attribute (values are kept; GORM's soft delete only
// flips deleted_at).
func (ar *AttributeRepository) Delete(ctx context.Context, attributeID int) error {
	return ar.db.WithContext(ctx).Delete(&entities.Attribute{}, attributeID).Error
}

// SetActive flips the is_active flag of an attribute.
func (ar *AttributeRepository) SetActive(ctx context.Context, attributeID int, active bool) error {
	return ar.db.WithContext(ctx).
		Model(&entities.Attribute{}).
		Where("id = ?", attributeID).
		Update("is_active", active).Error
}
