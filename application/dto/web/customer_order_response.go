package responses

import (
	"encoding/json"
	"shop/domain/entities"
	"shop/pkg/util"
	"time"
)

type CustomerOrder struct {
	ID                       uint
	OrderNumber              string
	PaymentStatus            int
	TotalOriginalPrice       uint
	TotalSalePrice           uint
	PrettyTotalSalePrice     string
	PrettyTotalOriginalPrice string
	ShippingFee              uint
	PackagingFee             uint
	ShippingFree             bool
	GrandTotal               uint
	PrettyGrandTotal         string
	CreatedAt                time.Time
	Discount                 uint
	OrderStatus              uint
	OrderStatusText          string
	OrderItems               *CustomerOrderItems
	Address                  *Address
}

type CustomerOrders struct {
	Data []CustomerOrder
}

func ToCustomerOrders(ordersList []*entities.Order) *CustomerOrders {
	var oResponse CustomerOrders
	for _, o := range ordersList {
		oResponse.Data = append(oResponse.Data, *ToCustomerOrder(o))
	}
	return &oResponse
}

func ToCustomerOrder(o *entities.Order) *CustomerOrder {
	orderResponse := CustomerOrder{
		ID:                       o.ID,
		OrderNumber:              o.OrderNumber,
		PaymentStatus:            o.PaymentStatus,
		TotalOriginalPrice:       o.TotalOriginalPrice,
		TotalSalePrice:           o.TotalSalePrice,
		PrettyTotalOriginalPrice: util.PrettyPrice(int(o.TotalOriginalPrice)),
		PrettyTotalSalePrice:     util.PrettyPrice(int(o.TotalSalePrice)),
		ShippingFee:              o.ShippingFee,
		PackagingFee:             o.PackagingFee,
		ShippingFree:             o.ShippingFree,
		GrandTotal:               o.GrandTotal,
		PrettyGrandTotal:         util.PrettyPrice(int(o.GrandTotal)),
		CreatedAt:                o.CreatedAt,
		Discount:                 o.Discount,
		OrderStatus:              o.OrderStatus,
		OrderStatusText:          CustomerOrderStatusMap(o.OrderStatus),
		OrderItems:               ToCustomerOrderItems(o.OrderItems),
		Address:                  ToAddress(o.Address),
	}

	// بررسی وجود Payment
	//if o.Payment.ID != 0 {
	//	orderResponse.Payment = ToPayment(o.Payment)
	//}

	return &orderResponse
}

func CustomerOrderStatusMap(status uint) string {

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

type CustomerOrderItem struct {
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
	ProductSlug          string
	ProductImage         string
	OrderItemAttributes  *OrderItemAttributes
}

type CustomerOrderItems struct {
	Data []CustomerOrderItem
}

func ToCustomerOrderItem(oItem *entities.OrderItem) *CustomerOrderItem {
	image := ""
	if oItem.Product.ProductImages != nil && len(oItem.Product.ProductImages) > 0 && oItem.Product.ProductImages[0] != nil {
		image = util.GetProductStoragePath() + oItem.Product.ProductImages[0].Path
	}
	return &CustomerOrderItem{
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
		ProductSlug:          oItem.Product.Slug,
		ProductImage:         image,

		OrderItemAttributes: ToOrderItemAttributes(oItem.Product.VariantAttributeValues),
	}
}

func ToCustomerOrderItems(oItems []*entities.OrderItem) *CustomerOrderItems {
	var orderItems CustomerOrderItems
	for _, oItem := range oItems {
		orderItems.Data = append(orderItems.Data, *ToCustomerOrderItem(oItem))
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
	var orderItemAttributes OrderItemAttributes
	for _, vav := range vavs {
		if vav.AttributeValue == nil {
			continue
		}
		orderItemAttributes.Data = append(orderItemAttributes.Data, *ToOrderItemAttribute(vav.AttributeValue))
	}
	return &orderItemAttributes
}

type address struct {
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
