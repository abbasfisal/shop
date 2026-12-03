package handlers

import (
	errors2 "errors"
	"log"
	"net/http"
	"os"
	"shop/domain/domain_err"
	"shop/infrastructure/messages"
	"shop/infrastructure/payment/zarinpal"
	"shop/infrastructure/sms/kavenegar"
	"shop/interfaces/http/response"
	"shop/pkg/errors"
	"shop/pkg/helpers"
	"shop/pkg/sessions"
	"strconv"

	"github.com/gin-gonic/gin"
)

// newPaymentGateway returns the configured payment gateway. In demo mode
// (PAYMENT_MOCK=true or ZARINPAL_MERCHANTID=mock) it returns an offline mock so
// the full order flow completes end-to-end without a real bank.
func newPaymentGateway() (*zarinpal.Zarinpal, error) {
	if os.Getenv("PAYMENT_MOCK") == "true" || os.Getenv("ZARINPAL_MERCHANTID") == "mock" {
		return zarinpal.NewMock(), nil
	}
	return zarinpal.NewZarinpal(os.Getenv("ZARINPAL_MERCHANTID"), false)
}

func (p PublicHandler) Payment(c *gin.Context) {
	customer, ok := helpers.GetAuthUser(c)
	if !ok || customer.ID == 0 {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// resolve the address the customer picked at checkout (radio → session →
	// primary address fallback) and make sure it is complete.
	addressID := formUint(c, "address_id")
	if addressID == 0 {
		if v, perr := strconv.ParseUint(sessions.GET(c, "selected_address_id"), 10, 64); perr == nil {
			addressID = uint(v)
		}
	}
	address, aErr := p.accountSrv.GetAddress(c, customer.ID, addressID)
	if aErr.Code != 0 || address == nil ||
		address.ReceiverName == "" ||
		address.ReceiverMobile == "" ||
		address.ReceiverAddress == "" ||
		address.ReceiverPostalCode == "" {

		sessions.Set(c, "message", custom_messages.FillAddress)
		c.Redirect(http.StatusFound, c.Request.Referer())
		return
	}
	// remember the choice so a retry keeps the same address
	sessions.Set(c, "selected_address_id", strconv.FormatUint(uint64(address.ID), 10))

	zarin, err := newPaymentGateway()
	if err != nil {
		log.Println("[zarinpal err]:", err)
		sessions.Set(c, "message", domain_err.InternalServerError)
		c.Redirect(http.StatusFound, c.Request.Referer())

		return
	}

	_, paymentEntity, inventoryID, paymentError := p.homeSrv.ProcessOrderPayment(c, zarin, address.ID)

	if paymentError != nil {

		if errors2.Is(paymentError, domain_err.InternalServerErr) {

			sessions.Set(c, "message", domain_err.InternalServerError)
		}
		if errors2.Is(paymentError, domain_err.OutOfStock) {

			errors.Init()
			errors.Add(strconv.Itoa(int(inventoryID)), "موجودی محصول کافی نمی باشد")
			sessions.Set(c, "errors", errors.ToString())
		}

		c.Redirect(http.StatusFound, "/checkout/cart")
		return
	}

	//redirect to bank gateway

	c.Redirect(http.StatusPermanentRedirect, paymentEntity.PaymentURL)
	return
}

func (p PublicHandler) VerifyPayment(c *gin.Context) {

	authority := c.Request.URL.Query().Get("Authority")
	if authority == "" {
		response.CustomerRender(c, http.StatusPermanentRedirect, "404", gin.H{})
		return
	}
	//if status == "NOK" {
	//	//payment was canceled by user of failed
	//}

	//get payment , order(preload OrderItems)
	order, customer, pErr := p.homeSrv.GetPaymentBy(c, authority)

	if pErr != nil || order.Payment.ID <= 0 {
		response.CustomerRender(c, http.StatusPermanentRedirect, "404", gin.H{})
		return
	}

	zarin, err := newPaymentGateway()
	if err != nil {
		log.Println("[zarinpal err]:", err)
		response.CustomerRender(c, http.StatusInternalServerError, "500", gin.H{})
		return
	}

	// call zarinPal to check payment status
	verified, refID, statusCode, vErr := zarin.PaymentVerification(int(order.Payment.Amount), authority)
	if vErr != nil || !verified || (statusCode != 100 && statusCode != 101) {

	}

	go func() {
		log.Println("-------- call VerifyPayment ----------")
		p.homeSrv.VerifyPayment(c, order, refID, verified)
	}()

	if statusCode == 100 {
		go func() {
			log.Println("send success shopping sms to customer ", customer.Mobile)
			kavenegar.SendSuccShop(customer.Mobile, order.OrderNumber)
		}()
	}

	if verified {
		response.CustomerRender(c, http.StatusOK, "shopping_complete_buy",
			gin.H{
				"ORDER_NUMBER": order.OrderNumber,
			})
		return
	}

	if !verified || vErr != nil {
		//customer canceled payment
		response.CustomerRender(c, http.StatusOK, "shopping_no_complete_buy",
			gin.H{
				"ORDER_NUMBER": order.OrderNumber,
			})
		return
	}

}
