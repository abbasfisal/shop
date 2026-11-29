package customer

import (
	"shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/domain/entities"

	"github.com/gin-gonic/gin"
)

type CustomerServiceInterface interface {
	Index(c *gin.Context, query, status string) (*responses.CustomerLists, domain_err.CustomError)
	Show(c *gin.Context, id uint) (*responses.CustomerDetail, domain_err.CustomError)
	Update(c *gin.Context, customer *entities.Customer) domain_err.CustomError
	Delete(c *gin.Context, id uint) domain_err.CustomError
}