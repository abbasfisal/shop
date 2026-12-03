package responses

import (
	"shop/domain/entities"
	"time"
)

type Order struct {
	CustomerID         uint
	OrderID            uint
	OrderNumber        string
	PaymentStatus      int
	TotalOriginalPrice uint
	TotalSalePrice     uint
	Discount           uint
	CouponID           uint
	CouponCode         string
	OrderStatus        uint
	OrderStatusText    string
	// fee snapshot (see entities.Order): GrandTotal is what was charged
	ShippingFee  uint
	PackagingFee uint
	ShippingFree bool
	GrandTotal   uint
	CreatedAt    time.Time
	OrderItems   *OrderItems
	Payment      *Payment

	// enriched for the admin list (not stored on the order row)
	CustomerName   string
	CustomerMobile string
	ItemsCount     int
}

type Orders struct {
	Data []Order
}

func ToOrders(ordersList []*entities.Order) *Orders {

	var oResponse Orders
	if ordersList == nil {
		return &Orders{Data: []Order{}}
	}
	for _, o := range ordersList {
		if o == nil {
			continue
		}
		oResponse.Data = append(oResponse.Data, *ToOrder(o))
	}
	return &oResponse
}

func ToOrder(o *entities.Order) *Order {

	orderResponse := Order{
		CustomerID:         o.CustomerID,
		OrderID:            o.ID,
		OrderNumber:        o.OrderNumber,
		PaymentStatus:      o.PaymentStatus,
		TotalOriginalPrice: o.TotalOriginalPrice,
		TotalSalePrice:     o.TotalSalePrice,
		Discount:           o.Discount,
		CouponID:           o.CouponID,
		CouponCode:         o.CouponCode,
		OrderStatus:        o.OrderStatus,
		ShippingFee:        o.ShippingFee,
		PackagingFee:       o.PackagingFee,
		ShippingFree:       o.ShippingFree,
		GrandTotal:         o.GrandTotal,
		CreatedAt:          o.CreatedAt,
		OrderStatusText:    OrderStatusMap(o.OrderStatus),
	}

	if o.OrderItems != nil {
		orderResponse.OrderItems = ToOrderItems(o.OrderItems)
		orderResponse.ItemsCount = len(o.OrderItems)
	}

	if o.Payment != nil {
		orderResponse.Payment = ToPayment(o.Payment)

	}

	return &orderResponse
}

func OrderStatusMap(status uint) string {

	switch status {
	case 0:
		return "در حال پرداخت"
	case 1:
		return "پرداخت شده"
	case 2:
		return "لغو شده"
	default:
		return "نامعلوم"
	}
}

//------------- order item

type OrderItem struct {
	CustomerID         uint
	OrderID            uint
	ProductID          uint
	InventoryID        uint
	Quantity           uint
	OriginalPrice      uint
	SalePrice          uint
	TotalOriginalPrice uint
	TotalSalePrice     uint
}
type OrderItems struct {
	Data []OrderItem
}

func ToOrderItem(oItem *entities.OrderItem) *OrderItem {
	return &OrderItem{
		CustomerID:         oItem.CustomerID,
		OrderID:            oItem.OrderID,
		ProductID:          oItem.ProductID,
		InventoryID:        oItem.InventoryID,
		Quantity:           oItem.Quantity,
		OriginalPrice:      oItem.OriginalPrice,
		SalePrice:          oItem.SalePrice,
		TotalOriginalPrice: oItem.TotalOriginalPrice,
		TotalSalePrice:     oItem.TotalSalePrice,
	}
}

func ToOrderItems(oItems []*entities.OrderItem) *OrderItems {
	if oItems == nil {
		return &OrderItems{}
	}

	var orderItems OrderItems
	for _, oItem := range oItems {
		orderItems.Data = append(orderItems.Data, *ToOrderItem(oItem))
	}
	return &orderItems
}
