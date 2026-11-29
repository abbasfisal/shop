package customer

import (
	"shop/domain/entities"
	"shop/domain/repositories"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CustomerRepository struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) repositories.CustomerRepositoryInterface {
	return &CustomerRepository{db: db}
}

func (cr *CustomerRepository) GetAll(c *gin.Context) ([]*entities.Customer, error) {
	var customers []*entities.Customer
	if err := cr.db.WithContext(c).Find(&customers).Error; err != nil {
		return nil, err
	}
	return customers, nil
}

// GetList returns customers enriched with purchase aggregates, optionally
// filtered by a free-text query (name/mobile) and by active status.
func (cr *CustomerRepository) GetList(c *gin.Context, query, status string) ([]*entities.CustomerListRow, error) {
	sql := `
		SELECT c.id, c.first_name, c.last_name, c.mobile, c.active, c.created_at,
		       COUNT(o.id) AS order_count,
		       COALESCE(SUM(o.total_sale_price), 0) AS total_spent,
		       MAX(o.created_at) AS last_order_at
		FROM customers c
		LEFT JOIN orders o ON o.customer_id = c.id AND o.deleted_at IS NULL
		WHERE c.deleted_at IS NULL
	`
	args := make([]interface{}, 0, 4)
	if query != "" {
		sql += ` AND (c.first_name ILIKE ? OR c.last_name ILIKE ? OR c.mobile ILIKE ?) `
		like := "%" + query + "%"
		args = append(args, like, like, like)
	}
	switch status {
	case "active":
		sql += ` AND c.active = TRUE `
	case "inactive":
		sql += ` AND c.active = FALSE `
	}
	sql += ` GROUP BY c.id ORDER BY c.created_at DESC `

	var rows []*entities.CustomerListRow
	if err := cr.db.WithContext(c).Raw(sql, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (cr *CustomerRepository) FindByID(c *gin.Context, id uint) (*entities.Customer, error) {
	var customer entities.Customer
	if err := cr.db.WithContext(c).First(&customer, id).Error; err != nil {
		return nil, err
	}
	return &customer, nil
}

func (cr *CustomerRepository) GetStats(c *gin.Context, id uint) (*entities.CustomerStats, error) {
	var stats entities.CustomerStats
	err := cr.db.WithContext(c).Raw(`
		SELECT COUNT(o.id) AS order_count,
		       COALESCE(SUM(o.total_sale_price), 0) AS total_spent,
		       MAX(o.created_at) AS last_order_at
		FROM orders o
		WHERE o.customer_id = ? AND o.deleted_at IS NULL
	`, id).Scan(&stats).Error
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (cr *CustomerRepository) GetAddresses(c *gin.Context, id uint) ([]entities.Address, error) {
	var addresses []entities.Address
	if err := cr.db.WithContext(c).
		Where("customer_id = ? AND deleted_at IS NULL", id).
		Order("created_at DESC").
		Find(&addresses).Error; err != nil {
		return nil, err
	}
	return addresses, nil
}

func (cr *CustomerRepository) GetOrders(c *gin.Context, id uint) ([]entities.Order, error) {
	var orders []entities.Order
	if err := cr.db.WithContext(c).
		Where("customer_id = ? AND deleted_at IS NULL", id).
		Order("created_at DESC").
		Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (cr *CustomerRepository) Update(c *gin.Context, customer *entities.Customer) error {
	return cr.db.WithContext(c).
		Model(&entities.Customer{}).
		Where("id = ?", customer.ID).
		Select("first_name", "last_name", "mobile", "active").
		Updates(customer).Error
}

func (cr *CustomerRepository) Delete(c *gin.Context, id uint) error {
	return cr.db.WithContext(c).Delete(&entities.Customer{}, id).Error
}