package responses

import (
	"encoding/json"
	"shop/domain/entities"
	"shop/pkg/util"
	"time"
)

type AdminOrder struct {
	ID                 uint
	CustomerID         uint
	OrderNumber        string
	PaymentStatus      int
	TotalOriginalPrice uint
	TotalSalePrice     uint
	ShippingFee        uint
	PackagingFee       uint
	ShippingFree       bool
	GrandTotal         uint
	CreatedAt          time.Time
	Discount           uint
	OrderNote          string
	OrderStatus        uint
	OrderStatusText    string
	OrderItems         *AdminOrderItems
	Payment            *Payment
	Address            *Address
}

type AdminOrders struct {
	Data []AdminOrder
}

func ToAdminOrder(o *entities.Order) *AdminOrder {
	orderResponse := AdminOrder{
		ID:                 o.ID,
		CustomerID:         o.CustomerID,
		OrderNumber:        o.OrderNumber,
		PaymentStatus:      o.PaymentStatus,
		TotalOriginalPrice: o.TotalOriginalPrice,
		TotalSalePrice:     o.TotalSalePrice,
		ShippingFee:        o.ShippingFee,
		PackagingFee:       o.PackagingFee,
		ShippingFree:       o.ShippingFree,
		GrandTotal:         o.GrandTotal,
		CreatedAt:          o.CreatedAt,
		Discount:           o.Discount,
		OrderStatus:        o.OrderStatus,
		OrderNote:          o.Note,
		OrderStatusText:    AdminOrderStatusMap(o.OrderStatus),
		Address:            ToAddress(o.Address),
	}

	if o.OrderItems != nil {
		orderResponse.OrderItems = ToAdminOrderItems(o.OrderItems)
	}

	if o.Payment != nil {
		orderResponse.Payment = ToPayment(o.Payment)
	}

	return &orderResponse
}

func AdminOrderStatusMap(status uint) string {

	switch status {
	case entities.OrderPending: //0
		return "در حال پرداخت"
	case entities.OrderConfirmed:
		return "پرداخت شده"
	case entities.OrderCancelled:
		return "لغو شده"
	case entities.OrderPreparing:
		return "در حال آماده سازی"
	case entities.OrderReadyToShip:
		return "آماده برای ارسال"
	case entities.OrderShipped:
		return "ارسال شده"
	case entities.OrderInTransit:
		return "در مسیر ارسال"
	case entities.OrderDelivered:
		return "تحویل داده شده"
	case entities.OrderReturned:
		return "مرجوع شده"
	case entities.OrderCompleted:
		return "تکمیل شده"
	case entities.OrderUnderReview:
		return "اختلاف یا مشکل"
	default:
		return "نامعلوم"
	}
}

//------------- order item

type AdminOrderItem struct {
	CustomerID         uint
	OrderID            uint
	InventoryID        uint
	Quantity           uint
	OriginalPrice      uint
	SalePrice          uint
	TotalOriginalPrice uint
	TotalSalePrice     uint

	ProductID            uint
	ProductTitle         string
	ProductOriginalPrice uint
	ProductSalePrice     uint
	ProductSku           string
	ProductImage         string
	ProductStock         uint
	OrderItemAttributes  OrderItemAttributes
}

type AdminOrderItems struct {
	Data []AdminOrderItem
}

func ToAdminOrderItem(oItem *entities.OrderItem) *AdminOrderItem {
	image := ""
	if oItem.Product.ProductImages != nil && len(oItem.Product.ProductImages) > 0 && oItem.Product.ProductImages[0] != nil {
		image = util.GetProductStoragePath() + oItem.Product.ProductImages[0].Path
	}
	return &AdminOrderItem{
		CustomerID:         oItem.CustomerID,
		OrderID:            oItem.OrderID,
		ProductID:          oItem.ProductID,
		InventoryID:        oItem.InventoryID,
		Quantity:           oItem.Quantity,
		OriginalPrice:      oItem.OriginalPrice,
		SalePrice:          oItem.SalePrice,
		TotalOriginalPrice: oItem.TotalOriginalPrice,
		TotalSalePrice:     oItem.TotalSalePrice,

		ProductTitle:         oItem.Product.Title,
		ProductOriginalPrice: oItem.OriginalPrice,
		ProductSalePrice:     oItem.SalePrice,
		ProductSku:           oItem.Product.Sku,
		ProductImage:         image,
		ProductStock:         oItem.Product.AvailableStock,

		OrderItemAttributes: *ToOrderItemAttributes(oItem.Product.VariantAttributeValues),
	}
}

func ToAdminOrderItems(oItems []*entities.OrderItem) *AdminOrderItems {
	var orderItems AdminOrderItems
	for _, oItem := range oItems {
		orderItems.Data = append(orderItems.Data, *ToAdminOrderItem(oItem))
	}
	return &orderItems
}

type OrderItemAttributes struct {
	Data []OrderItemAttribute
}
type OrderItemAttribute struct {
	Title string
	Value string
}

func ToOrderItemAttribute(attributeValue *entities.AttributeValue) *OrderItemAttribute {
	return &OrderItemAttribute{
		Title: attributeValue.AttributeTitle,
		Value: attributeValue.Value,
	}
}
func ToOrderItemAttributes(vavs []*entities.VariantAttributeValue) *OrderItemAttributes {
	var a OrderItemAttributes
	for _, vav := range vavs {
		if vav.AttributeValue == nil {
			continue
		}
		a.Data = append(a.Data, *ToOrderItemAttribute(vav.AttributeValue))
	}
	return &a
}

type Address struct {
	ReceiverName       string
	ReceiverMobile     string
	ReceiverAddress    string
	ReceiverPostalCode string
}

func ToAddress(address string) *Address {
	var add Address
	err := json.Unmarshal([]byte(address), &add)
	if err != nil {
		return nil
	}
	return &add
}
