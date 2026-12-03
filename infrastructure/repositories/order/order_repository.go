package order

import (
	"fmt"
	"shop/application/dto/admin"
	"shop/domain/entities"
	"shop/domain/repositories"
	"shop/interfaces/http/requests/admin"
	"shop/pkg/pagination"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) repositories.OrderRepositoryInterface {
	return &OrderRepository{db: db}
}

func (oRepo *OrderRepository) GetOrders(c *gin.Context) (pagination.Pagination, error) {

	// Convert query parameters from string to int
	limitStr := c.Query("limit")
	pageStr := c.Query("page")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 { // Default to 10 if invalid
		limit = 10
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 { // Default to 1 if invalid
		page = 1
	}
	var pg = pagination.Pagination{
		Limit: limit,
		Page:  page,
	}

	// ---- filters (all optional) ----
	var conds []string
	// sidebar: سفارشات امروز → /admins/orders?today=1
	if c.Query("today") == "1" {
		conds = append(conds, "created_at >= CURRENT_DATE")
	}
	if v := strings.TrimSpace(c.Query("order_number")); v != "" {
		conds = append(conds, "order_number = '"+escapeOrderSQL(v)+"'")
	}
	if v := strings.TrimSpace(c.Query("status")); v != "" {
		if n, sErr := strconv.Atoi(v); sErr == nil && n >= 0 {
			conds = append(conds, "order_status = "+strconv.Itoa(n))
		}
	}
	if v := strings.TrimSpace(c.Query("from")); v != "" {
		conds = append(conds, "created_at >= '"+escapeOrderSQL(v)+"'")
	}
	if v := strings.TrimSpace(c.Query("to")); v != "" {
		conds = append(conds, "created_at <= '"+escapeOrderSQL(v)+" 23:59:59'")
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + escapeOrderLike(q) + "%"
		conds = append(conds, "customer_id IN (SELECT id FROM customers WHERE deleted_at IS NULL AND (first_name ILIKE '"+
			like+"' OR last_name ILIKE '"+like+"' OR mobile ILIKE '"+like+"'))")
	}
	condition := strings.Join(conds, " AND ")

	var orders []*entities.Order
	paginateQuery, exist := pagination.Paginate(c, condition, &orders, &pg, oRepo.db)

	if !exist {
		return pg, gorm.ErrRecordNotFound
	}

	if pErr := paginateQuery(oRepo.db).Where(condition).Preload("OrderItems").Find(&orders).Error; pErr != nil {
		return pg, pErr
	}

	pg.Rows = responses.ToOrders(orders)

	// enrich rows with the customer name / mobile (orders has no Customer relation)
	if pageData, ok := pg.Rows.(*responses.Orders); ok && len(pageData.Data) > 0 {
		ids := make([]uint, 0, len(pageData.Data))
		for _, o := range pageData.Data {
			ids = append(ids, o.CustomerID)
		}
		var customers []entities.Customer
		oRepo.db.WithContext(c).Where("id IN ? AND deleted_at IS NULL", ids).Find(&customers)
		nameByID := make(map[uint]entities.Customer, len(customers))
		for _, cust := range customers {
			nameByID[cust.ID] = cust
		}
		for i := range pageData.Data {
			if cust, found := nameByID[pageData.Data[i].CustomerID]; found {
				pageData.Data[i].CustomerName = strings.TrimSpace(cust.FirstName + " " + cust.LastName)
				pageData.Data[i].CustomerMobile = cust.Mobile
			}
		}
	}

	return pg, nil
}

// escapeOrderSQL neutralizes single quotes for the raw condition string.
func escapeOrderSQL(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// escapeOrderLike escapes LIKE wildcards so a literal % / _ / \ is matched.
func escapeOrderLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

func (oRepo *OrderRepository) FindOrderBy(c *gin.Context, orderID int) (*entities.Order, *entities.Customer, error) {
	var order entities.Order
	var customer entities.Customer

	//برای گرفتن دیتای جدول
	//product_attributes
	//مجبور هستیم که ابتدا دو ستون
	//product_id , inventory_id
	//که در جدول order_items هستند
	// رو بدست بیاریم و بعد نتایج اونها رو درون preload استفاده کنیم

	var productAndInventory []struct {
		ProductID   uint
		InventoryID uint
	}
	if err := oRepo.db.WithContext(c).
		Table("order_items").
		Select("product_id , inventory_id").
		Where("order_id = ?", orderID).
		Scan(&productAndInventory).Error; err != nil {
		return nil, nil, err
	}

	//حالا نتایج رو به صورت اسلایس در میاریم که مستقیم بشه درون preload استفاده کرد
	var productIDs, inventoryIDs []uint
	for _, item := range productAndInventory {
		productIDs = append(productIDs, item.ProductID)
		inventoryIDs = append(inventoryIDs, item.InventoryID)
	}

	if err := oRepo.db.WithContext(c).
		Preload("OrderItems.Product.VariantAttributeValues",
			"variant_attribute_values.product_id IN (?) AND variant_attribute_values.variant_id IN (?)",
			productIDs, inventoryIDs,
		).
		Preload("OrderItems.Product.VariantAttributeValues.AttributeValue").
		Preload("OrderItems.Product.ProductImages").
		Preload("Payment").
		First(&order, orderID).Error; err != nil {
		return nil, nil, err
	}

	//select customer
	if err := oRepo.db.WithContext(c).Preload("Address").First(&customer, order.CustomerID).Error; err != nil {
		return nil, nil, err
	}

	return &order, &customer, nil
}

func (oRepo *OrderRepository) UpdateOrderStatusAndNote(c *gin.Context, orderID int, req *requests.UpdateOrderStatus) (*entities.Order, error) {
	var order entities.Order
	if err := oRepo.db.WithContext(c).Where("id=?", orderID).First(&order).Error; err != nil {
		return nil, err
	}

	// عدد منفی یک به این معنی هست که که ادمین نمیخواهد حالت پیشفرض وضعیت سفارش را تغییر دهد
	if req.Status != -1 {
		// بررسی معتبر بودن وضعیت سفارش
		//if req.Status < int(entities.OrderPending) || req.Status > int(entities.OrderCompleted) {
		//	return fmt.Errorf("وضعیت سفارش نامعتبر است")
		//}
		order.OrderStatus = uint(req.Status)
	}
	if req.Note != "" {
		order.Note = strings.TrimSpace(req.Note)
	}

	if err := oRepo.db.WithContext(c).Save(&order).Error; err != nil {
		return nil, nil
	}
	return &order, nil
}
func (oRepo *OrderRepository) CancelPendingOrders(c *gin.Context) {
	var orders []entities.Order

	tenMinutesAgo := time.Now().Add(-10 * time.Minute)
	err := oRepo.db.Where("created_at <=? AND status=?", tenMinutesAgo, entities.OrderPending).Find(&orders).Error
	if err != nil {
		fmt.Println("cancel Pending Orders Err:", err)
	}

	for _, order := range orders {
		fmt.Println("order id :", order.ID)
	}

}
