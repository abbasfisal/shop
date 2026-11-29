package handlers

import (
	"net/http"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/interfaces/http/requests/admin"
	"shop/interfaces/http/response"
	"shop/pkg/sessions"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
)

// IndexCustomer lists customers with search (q) and status filter, enriched
// with order count / total spent / last order.
func (a *AdminHandler) IndexCustomer(c *gin.Context) {
	customers, err := a.customerSrv.Index(c, c.Query("q"), c.Query("status"))
	if err.Code == 404 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
	}
	if err.Code == 500 {
		sessions.Set(c, "message", domain_err.InternalServerError)
	}

	response.Render(c, http.StatusOK, "admin_index_customer", gin.H{
		"TITLE":     "مدیریت مشتریان",
		"CUSTOMERS": customers,
		"Q":         c.Query("q"),
		"STATUS":    c.Query("status"),
	})
}

// ShowCustomer renders the full customer profile (stats, addresses, orders).
func (a *AdminHandler) ShowCustomer(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	detail, err := a.customerSrv.Show(c, id)
	if err.Code == 404 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, "/admins/customers")
		return
	}
	if err.Code == 500 {
		sessions.Set(c, "message", domain_err.InternalServerError)
		c.Redirect(http.StatusFound, "/admins/customers")
		return
	}

	response.Render(c, http.StatusOK, "admin_show_customer", gin.H{
		"TITLE":     "مشاهده مشتری",
		"CUSTOMER":  detail.Customer,
		"STATS":     detail.Stats,
		"ADDRESSES": detail.Addresses,
		"ORDERS":    detail.Orders,
	})
}

// EditCustomer renders the edit form.
func (a *AdminHandler) EditCustomer(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	detail, err := a.customerSrv.Show(c, id)
	if err.Code != 0 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, "/admins/customers")
		return
	}

	response.Render(c, http.StatusOK, "admin_edit_customer", gin.H{
		"TITLE":    "ویرایش مشتری",
		"CUSTOMER": detail.Customer,
	})
}

// UpdateCustomer applies the edit form.
func (a *AdminHandler) UpdateCustomer(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	if id == 0 {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/customers")
		return
	}

	var req requests.UpdateCustomerRequest
	if bErr := c.ShouldBind(&req); bErr != nil {
		sessions.Set(c, "message", domain_err.IsRequired)
		c.Redirect(http.StatusFound, "/admins/customers/"+c.Param("id")+"/edit")
		return
	}

	customer := &entities.Customer{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Mobile:    req.Mobile,
		Active:    req.Active,
	}
	customer.ID = id

	if err := a.customerSrv.Update(c, customer); err.Code != 0 {
		sessions.Set(c, "message", domain_err.UpdateWasFailed)
		c.Redirect(http.StatusFound, "/admins/customers/"+c.Param("id")+"/edit")
		return
	}

	sessions.Set(c, "message", domain_err.SuccessfullyUpdated)
	c.Redirect(http.StatusFound, "/admins/customers/"+c.Param("id"))
}

// ToggleCustomer flips the active flag (lock/unlock).
func (a *AdminHandler) ToggleCustomer(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	detail, err := a.customerSrv.Show(c, id)
	if err.Code != 0 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, "/admins/customers")
		return
	}

	customer := &entities.Customer{
		FirstName: detail.Customer.FirstName,
		LastName:  detail.Customer.LastName,
		Mobile:    detail.Customer.Mobile,
		Active:    !detail.Customer.Status,
	}
	customer.ID = id

	if err := a.customerSrv.Update(c, customer); err.Code != 0 {
		sessions.Set(c, "message", domain_err.UpdateWasFailed)
	}
	c.Redirect(http.StatusFound, "/admins/customers/"+c.Param("id"))
}

// DeleteCustomer soft-deletes a customer.
func (a *AdminHandler) DeleteCustomer(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	if err := a.customerSrv.Delete(c, id); err.Code != 0 {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
	} else {
		sessions.Set(c, "message", domain_err.SuccessfullyUpdated)
	}
	c.Redirect(http.StatusFound, "/admins/customers")
}