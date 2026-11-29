package entities

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	gorm.Model
	Mobile    string `gorm:"index:unique"`
	FirstName string
	LastName  string
	Active    bool
	Gender    string
	BirthDate *time.Time
	Avatar    string
	//Gender    bool //true:male , false:female
	//DateOfBirth

	//--------- Relation
	Address Address   `gorm:"foreignKey:CustomerID"`
	Carts   []Cart    `gorm:"foreignKey:CustomerID"`
	Orders  []Order   `gorm:"foreignKey:CustomerID"`
	Session []Session `gorm:"foreignKey:CustomerID"`
}

// CustomerListRow is one row of the admin customer list, enriched with
// purchase aggregates computed by the repository.
type CustomerListRow struct {
	ID          uint       `gorm:"column:id"`
	FirstName   string     `gorm:"column:first_name"`
	LastName    string     `gorm:"column:last_name"`
	Mobile      string     `gorm:"column:mobile"`
	Active      bool       `gorm:"column:active"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	OrderCount  int        `gorm:"column:order_count"`
	TotalSpent  float64    `gorm:"column:total_spent"`
	LastOrderAt *time.Time `gorm:"column:last_order_at"`
}

// CustomerStats is the purchase summary shown on the customer detail page.
type CustomerStats struct {
	OrderCount  int        `gorm:"column:order_count"`
	TotalSpent  float64    `gorm:"column:total_spent"`
	LastOrderAt *time.Time `gorm:"column:last_order_at"`
}