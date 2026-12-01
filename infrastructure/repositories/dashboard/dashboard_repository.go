package dashboard

import (
	"shop/domain/entities"
	"shop/domain/repositories"
	"time"

	"gorm.io/gorm"
)

type DashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) repositories.DashboardRepositoryInterface {
	return &DashboardRepository{db: db}
}

// soldStatuses are the order statuses that count as revenue.
// (confirmed, preparing, ready, shipped, in-transit, delivered, completed)
const soldStatuses = "(1,3,4,5,6,7,9)"

func (d *DashboardRepository) GetDashboardStates() (*entities.DashboardData, error) {
	var data entities.DashboardData
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// ---- summary counters ----
	err := d.db.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN created_at >= ? AND order_status IN `+soldStatuses+` THEN total_sale_price ELSE 0 END),0) AS today_sales,
			COALESCE(SUM(CASE WHEN created_at >= ? AND order_status IN `+soldStatuses+` THEN total_sale_price ELSE 0 END),0) AS month_sales,
			COALESCE(SUM(CASE WHEN order_status IN `+soldStatuses+` THEN total_sale_price ELSE 0 END),0) AS total_revenue,
			COUNT(CASE WHEN created_at >= ? THEN 1 END) AS today_orders,
			COUNT(CASE WHEN order_status = ? THEN 1 END) AS pending_orders,
			COUNT(CASE WHEN order_status IN (1,3,4) THEN 1 END) AS processing_orders,
			COUNT(CASE WHEN order_status IN (5,6,7) THEN 1 END) AS shipped_orders,
			(SELECT COUNT(*) FROM customers WHERE deleted_at IS NULL) AS total_customers,
			(SELECT COUNT(*) FROM products  WHERE deleted_at IS NULL) AS total_products,
			(SELECT COUNT(*) FROM (
				SELECT p.id
				FROM products p
				LEFT JOIN product_variants pi ON pi.product_id = p.id AND pi.deleted_at IS NULL
				WHERE p.deleted_at IS NULL
				GROUP BY p.id
				HAVING COALESCE(SUM(pi.stock - pi.reserved_stock),0) < 5
			) low) AS low_stock_count
		FROM orders
	`, today, monthStart, today, entities.OrderPending).Scan(&data.Stats).Error
	if err != nil {
		return nil, err
	}

	// ---- last 10 orders ----
	err = d.db.Raw(`
		SELECT o.id, o.order_number, c.first_name AS customer,
		       o.total_sale_price AS total, o.order_status AS status, o.created_at
		FROM orders o
		JOIN customers c ON o.customer_id = c.id
		ORDER BY o.created_at DESC
		LIMIT 10
	`).Scan(&data.RecentOrders).Error
	if err != nil {
		return nil, err
	}

	// ---- 10 newest customers ----
	err = d.db.Raw(`
		SELECT c.id, c.first_name, c.last_name, c.mobile, c.created_at, COUNT(o.id) AS order_count
		FROM customers c
		LEFT JOIN orders o ON o.customer_id = c.id
		WHERE c.deleted_at IS NULL
		GROUP BY c.id
		ORDER BY c.created_at DESC
		LIMIT 10
	`).Scan(&data.NewUsers).Error
	if err != nil {
		return nil, err
	}

	// ---- low stock products ----
	err = d.db.Raw(`
		SELECT p.id, p.title AS name,
		       COALESCE(SUM(pi.stock - pi.reserved_stock),0) AS stock
		FROM products p
		LEFT JOIN product_variants pi ON pi.product_id = p.id AND pi.deleted_at IS NULL
		WHERE p.deleted_at IS NULL
		GROUP BY p.id
		HAVING COALESCE(SUM(pi.stock - pi.reserved_stock),0) < 5
		ORDER BY stock ASC
		LIMIT 10
	`).Scan(&data.LowStockItems).Error
	if err != nil {
		return nil, err
	}

	// ---- static counters (kept for backward compatibility) ----
	_ = d.db.Raw(`SELECT COUNT(id) AS total_customer FROM customers WHERE deleted_at IS NULL`).
		Scan(&data.StaticalReport.TotalCustomer).Error
	_ = d.db.Raw(`SELECT COUNT(id) AS total_product FROM products WHERE deleted_at IS NULL`).
		Scan(&data.StaticalReport.TotalProduct).Error

	// ---- payment report ----
	err = d.db.Raw(`
		SELECT
			COUNT(CASE WHEN status = ? THEN 1 END) AS successful_payments,
			COUNT(CASE WHEN status = ? THEN 1 END) AS failed_payments,
			COALESCE(SUM(CASE WHEN status = ? THEN amount ELSE 0 END),0) AS total_successful_sales
		FROM payments
	`, entities.OrderConfirmed, entities.OrderCancelled, entities.OrderConfirmed).Scan(&data.PaymentReport).Error
	if err != nil {
		return nil, err
	}

	// ---- last 7 days sales chart ----
	err = d.db.Raw(`
		SELECT to_char(d.day, 'YYYY-MM-DD') AS day,
		       COALESCE(SUM(o.total_sale_price),0) AS sales,
		       COUNT(o.id) AS orders
		FROM generate_series(?::date - interval '6 days', ?::date, interval '1 day') AS d(day)
		LEFT JOIN orders o
		       ON o.created_at::date = d.day::date AND o.order_status IN `+soldStatuses+`
		GROUP BY d.day
		ORDER BY d.day
	`, today, today).Scan(&data.SalesChart).Error
	if err != nil {
		return nil, err
	}
	// precompute bar heights (relative to the busiest day)
	var max float64
	for _, p := range data.SalesChart {
		if p.Sales > max {
			max = p.Sales
		}
	}
	for i := range data.SalesChart {
		if max > 0 {
			data.SalesChart[i].Height = int(data.SalesChart[i].Sales / max * 100)
		}
	}

	// ---- top 5 best-sellers ----
	err = d.db.Raw(`
		SELECT p.title, COALESCE(SUM(oi.total_sale_price),0) AS sales,
		       COALESCE(SUM(oi.quantity),0) AS qty
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		JOIN orders o ON o.id = oi.order_id AND o.order_status IN ` + soldStatuses + `
		WHERE oi.deleted_at IS NULL
		GROUP BY p.id, p.title
		ORDER BY sales DESC
		LIMIT 5
	`).Scan(&data.TopProducts).Error
	if err != nil {
		return nil, err
	}

	// ---- top 10 most-searched terms (storefront search log) ----
	_ = d.db.Raw(`
		SELECT LOWER(term) AS term, COUNT(*) AS count
		FROM search_queries
		WHERE term <> ''
		GROUP BY LOWER(term)
		ORDER BY count DESC
		LIMIT 10
	`).Scan(&data.TopSearches).Error

	return &data, nil
}
