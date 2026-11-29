package responses

import (
	"time"

	"shop/domain/entities"
)

type Customer struct {
	ID        uint
	FirstName string
	LastName  string
	Mobile    string
	Status    bool
}

type Customers struct {
	Data []Customer
}

func ToCustomers(customers []*entities.Customer) *Customers {
	if customers == nil {
		return &Customers{}
	}

	var cResponse Customers
	for _, p := range customers {
		cResponse.Data = append(cResponse.Data, *ToCustomer(p))
	}
	return &cResponse
}
func ToCustomer(c *entities.Customer) *Customer {
	return &Customer{
		ID:        c.ID,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Mobile:    c.Mobile,
		Status:    c.Active,
	}
}

// CustomerList is one enriched row of the admin customer list.
type CustomerList struct {
	ID          uint
	FirstName   string
	LastName    string
	Mobile      string
	Status      bool
	CreatedAt   time.Time
	OrderCount  int
	TotalSpent  float64
	LastOrderAt *time.Time
}

type CustomerLists struct {
	Data []CustomerList
}

func ToCustomerLists(rows []*entities.CustomerListRow) *CustomerLists {
	out := &CustomerLists{}
	if rows == nil {
		return out
	}
	for _, r := range rows {
		out.Data = append(out.Data, CustomerList{
			ID:          r.ID,
			FirstName:   r.FirstName,
			LastName:    r.LastName,
			Mobile:      r.Mobile,
			Status:      r.Active,
			CreatedAt:   r.CreatedAt,
			OrderCount:  r.OrderCount,
			TotalSpent:  r.TotalSpent,
			LastOrderAt: r.LastOrderAt,
		})
	}
	return out
}

// CustomerDetail is the full payload of the customer show/edit pages.
type CustomerDetail struct {
	Customer  Customer
	Stats     entities.CustomerStats
	Addresses []entities.Address
	Orders    []entities.Order
}

func ToCustomerDetail(c *entities.Customer, stats *entities.CustomerStats, addresses []entities.Address, orders []entities.Order) *CustomerDetail {
	return &CustomerDetail{
		Customer:  *ToCustomer(c),
		Stats:     *stats,
		Addresses: addresses,
		Orders:    orders,
	}
}