package handlers

import (
	errors2 "errors"
	"fmt"
	"net/http"
	"shop/domain/domain_err"
	"shop/interfaces/http/requests/admin"
	"shop/interfaces/http/response"
	"shop/pkg/sessions"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (a *AdminHandler) IndexOrders(c *gin.Context) {
	title := "لیست سفارشات"
	if c.Query("today") == "1" {
		title = "سفارشات امروز"
	}

	filter := gin.H{
		"Q":           c.Query("q"),
		"OrderNumber": c.Query("order_number"),
		"Status":      c.Query("status"),
		"From":        c.Query("from"),
		"To":          c.Query("to"),
		"Today":       c.Query("today") == "1",
	}

	orderPaginate, err := a.orderSrv.GetOrderPaginate(c)

	if err != nil {
		if errors2.Is(err, gorm.ErrRecordNotFound) {
			response.Render(c, http.StatusOK, "admin_index_order", gin.H{
				"TITLE":           title,
				"PRIMARY_MESSAGE": "سفارشی موجود نیست",
				"PAGINATION":      nil,
				"TODAY":           c.Query("today") == "1",
				"FILTER":          filter,
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"err": err,
		})
		return
	}

	response.Render(c, http.StatusOK, "admin_index_order", gin.H{
		"TITLE":      title,
		"PAGINATION": orderPaginate,
		"TODAY":      c.Query("today") == "1",
		"FILTER":     filter,
	})
	return
}

func (a *AdminHandler) ShowOrder(c *gin.Context) {

	//get and convert order id from url
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		sessions.Set(c, "message", "ID سفارش صحیح نمی باشد.")
		c.Redirect(http.StatusFound, "/admins/orders")
		return
	}

	orderRes, err := a.orderSrv.GetOrderBy(c, orderID)
	if err != nil {
		sessions.Set(c, "message", err.Error())
		c.Redirect(http.StatusFound, "/admins/orders")
		return
	}

	response.Render(c, http.StatusOK, "admin_show_order", gin.H{
		"TITLE":    "جزییات سفارش",
		"Customer": orderRes.Customer,
		"Data":     orderRes.Order,
	})
	return
}

func (a *AdminHandler) EditOrder(c *gin.Context) {
	//get order id from url
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/admins/orders")
		return
	}

	//bind request
	var req requests.UpdateOrderStatus
	bindErr := c.ShouldBind(&req)
	if bindErr != nil {
		sessions.Set(c, "message", domain_err.UpdateOrderFaileds)
		c.Redirect(http.StatusFound, fmt.Sprintf("/admins/orders/%d/details", orderID))
		return
	}

	url := fmt.Sprintf("/admins/orders/%d/details", orderID)

	//اگه ادمین دیتای خالی ارسال کنه برای مدل سفارش اتفاقی نباید بیفته
	if req.Note == "" && req.Status == -1 {
		c.Redirect(http.StatusFound, url)
		return
	}

	//update order
	if err := a.orderSrv.ChangeOrderStatus(c, orderID, &req); err != nil {
		sessions.Set(c, "message", domain_err.UpdateOrderFaileds)
		c.Redirect(http.StatusFound, url)
		return
	}

	sessions.Set(c, "message", domain_err.SuccessfullyUpdated)
	c.Redirect(http.StatusFound, url)
	return
}
