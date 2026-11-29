package repositories

import (
	"shop/domain/entities"

	"github.com/gin-gonic/gin"
)

type CustomerRepositoryInterface interface {
	GetAll(c *gin.Context) ([]*entities.Customer, error)
	GetList(c *gin.Context, query, status string) ([]*entities.CustomerListRow, error)
	FindByID(c *gin.Context, id uint) (*entities.Customer, error)
	GetStats(c *gin.Context, id uint) (*entities.CustomerStats, error)
	GetAddresses(c *gin.Context, id uint) ([]entities.Address, error)
	GetOrders(c *gin.Context, id uint) ([]entities.Order, error)
	Update(c *gin.Context, customer *entities.Customer) error
	Delete(c *gin.Context, id uint) error
}