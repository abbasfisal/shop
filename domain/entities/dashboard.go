package entities

import "time"

type DashboardStats struct {
	TodaySales       float64 `gorm:"column:today_sales"`
	MonthSales       float64 `gorm:"column:month_sales"`
	TotalRevenue     float64 `gorm:"column:total_revenue"`
	TodayOrders      int     `gorm:"column:today_orders"`
	PendingOrders    int     `gorm:"column:pending_orders"`
	ProcessingOrders int     `gorm:"column:processing_orders"`
	ShippedOrders    int     `gorm:"column:shipped_orders"`
	TotalCustomers   int     `gorm:"column:total_customers"`
	TotalProducts    int     `gorm:"column:total_products"`
	LowStockCount    int     `gorm:"column:low_stock_count"`
}

type RecentOrder struct {
	ID          uint      `gorm:"column:id"`
	OrderNumber string    `gorm:"column:order_number"`
	Customer    string    `gorm:"column:customer"`
	Total       float64   `gorm:"column:total"`
	Status      string    `gorm:"column:status"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

type NewUser struct {
	ID         uint      `gorm:"column:id"`
	FirstName  string    `gorm:"column:first_name"`
	LastName   string    `gorm:"column:last_name"`
	Mobile     string    `gorm:"column:mobile"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	OrderCount int       `gorm:"column:order_count"`
}

type LowStockProduct struct {
	ID    uint   `gorm:"column:id"`
	Name  string `gorm:"column:name"`
	Stock int    `gorm:"column:stock"`
}

type PaymentReport struct {
	SuccessfulPayments   int     `gorm:"column:successful_payments"`
	FailedPayments       int     `gorm:"column:failed_payments"`
	TotalSuccessfulSales float64 `gorm:"column:total_successful_sales"`
}

type StaticalReport struct {
	TotalCustomer int `gorm:"column:total_customer"`
	TotalProduct  int `gorm:"column:total_product"`
}

// SalesPoint is one bar of the last-7-days sales chart. Height is a 0..100
// percentage relative to the busiest day, precomputed so the template needs
// no arithmetic.
type SalesPoint struct {
	Day    string  `gorm:"column:day"`
	Sales  float64 `gorm:"column:sales"`
	Orders int     `gorm:"column:orders"`
	Height int     `gorm:"-"`
}

// TopProduct is a best-seller row for the dashboard.
type TopProduct struct {
	Title string  `gorm:"column:title"`
	Sales float64 `gorm:"column:sales"`
	Qty   int     `gorm:"column:qty"`
}

type DashboardData struct {
	Stats          DashboardStats
	RecentOrders   []RecentOrder
	NewUsers       []NewUser
	LowStockItems  []LowStockProduct
	PaymentReport  PaymentReport
	StaticalReport StaticalReport
	SalesChart     []SalesPoint
	TopProducts    []TopProduct
	TopSearches    []TopSearchTerm
}
