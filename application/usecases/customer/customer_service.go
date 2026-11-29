package customer

import (
	"shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/domain/repositories"

	"github.com/gin-gonic/gin"
)

type CustomerService struct {
	repo repositories.CustomerRepositoryInterface
}

func NewCustomerService(customerRepo repositories.CustomerRepositoryInterface) CustomerServiceInterface {
	return &CustomerService{repo: customerRepo}
}

func (cs *CustomerService) Index(c *gin.Context, query, status string) (*responses.CustomerLists, domain_err.CustomError) {
	rows, err := cs.repo.GetList(c, query, status)
	if err != nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	return responses.ToCustomerLists(rows), domain_err.CustomError{}
}

func (cs *CustomerService) Show(c *gin.Context, id uint) (*responses.CustomerDetail, domain_err.CustomError) {
	customer, err := cs.repo.FindByID(c, id)
	if err != nil || customer == nil {
		return nil, domain_err.HandleError(err, domain_err.RecordNotFound)
	}
	stats, _ := cs.repo.GetStats(c, id)
	if stats == nil {
		stats = &entities.CustomerStats{}
	}
	addresses, _ := cs.repo.GetAddresses(c, id)
	orders, _ := cs.repo.GetOrders(c, id)
	return responses.ToCustomerDetail(customer, stats, addresses, orders), domain_err.CustomError{}
}

func (cs *CustomerService) Update(c *gin.Context, customer *entities.Customer) domain_err.CustomError {
	if err := cs.repo.Update(c, customer); err != nil {
		return domain_err.HandleError(err, domain_err.UpdateWasFailed)
	}
	return domain_err.CustomError{}
}

func (cs *CustomerService) Delete(c *gin.Context, id uint) domain_err.CustomError {
	if err := cs.repo.Delete(c, id); err != nil {
		return domain_err.HandleError(err, domain_err.SomethingWrongHappened)
	}
	return domain_err.CustomError{}
}