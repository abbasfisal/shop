package handlers

import (
	"net/http"
	"strconv"

	customerRes "shop/application/dto/web"
	"shop/application/usecases/account"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/interfaces/http/requests/web"
	"shop/interfaces/http/response"
	"shop/pkg/errors"
	"shop/pkg/helpers"
	"shop/pkg/sessions"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
)

// currentCustomerID returns the logged-in customer's id (0 if not authed).
func currentCustomerID(c *gin.Context) (uint, bool) {
	customer, ok := helpers.GetAuthUser(c)
	if !ok || customer.ID == 0 {
		return 0, false
	}
	return customer.ID, true
}

func formUint(c *gin.Context, key string) uint {
	v, _ := strconv.ParseUint(c.PostForm(key), 10, 64)
	return uint(v)
}

// couponView recomputes the applied coupon against the current cart so the
// displayed discount is always accurate (the cart total may have changed).
func (p PublicHandler) couponView(c *gin.Context) (code, discount, freeShipping string) {
	code = sessions.GET(c, "coupon_code")
	if code == "" {
		return "", "", ""
	}
	customer, ok := helpers.GetAuthUser(c)
	if !ok || customer.ID == 0 {
		return "", "", ""
	}
	itemsTotal := int64(customer.Cart.CartItem.TotalSalePrice)
	productIDs := make([]uint, 0, len(customer.Cart.CartItem.Data))
	for _, it := range customer.Cart.CartItem.Data {
		productIDs = append(productIDs, it.ProductID)
	}
	ctx := account.CouponContext{
		ItemsTotal:   itemsTotal,
		CustomerID:   customer.ID,
		ProductIDs:   productIDs,
		IsFirstOrder: p.accountSrv.CustomerOrderCount(c, customer.ID) == 0,
	}
	coupon, d, fs, err := p.accountSrv.CouponValidate(c, code, ctx)
	if err.Code != 0 {
		return "", "", ""
	}
	if fs {
		freeShipping = "1"
	}
	return coupon.Code, strconv.FormatInt(d, 10), freeShipping
}

// ---------------- wishlist ----------------

func (p PublicHandler) WishlistAdd(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	pid := formUint(c, "product_id")
	if pid > 0 {
		p.accountSrv.WishlistAdd(c, cid, pid)
	}
	c.Redirect(http.StatusFound, c.Request.Referer())
}

func (p PublicHandler) WishlistRemove(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	pid := formUint(c, "product_id")
	if pid > 0 {
		p.accountSrv.WishlistRemove(c, cid, pid)
	}
	c.Redirect(http.StatusFound, c.Request.Referer())
}

func (p PublicHandler) ShowWishlist(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	products, err := p.accountSrv.WishlistList(c, cid)
	if err.Code != 0 {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
	}
	response.CustomerRender(c, http.StatusOK, "wishlist", gin.H{
		"TITLE":      "علاقه‌مندی‌ها",
		"PRODUCTS":   products,
		"ACTIVE":     "wishlist",
		"MEDIA_PATH": util.GetProductStoragePath(),
	})
}

// ---------------- reviews ----------------

func (p PublicHandler) AddReview(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	pid := formUint(c, "product_id")
	rating, _ := strconv.Atoi(c.PostForm("rating"))
	review := &entities.Review{
		ProductID:  pid,
		CustomerID: cid,
		Rating:     rating,
		Comment:    c.PostForm("comment"),
	}
	if err := p.accountSrv.ReviewCreate(c, review); err.Code != 0 {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
	} else {
		sessions.Set(c, "message", "نظر شما ثبت شد و پس از تأیید نمایش داده می‌شود.")
	}
	c.Redirect(http.StatusFound, c.Request.Referer())
}

// ---------------- addresses ----------------

func (p PublicHandler) DeleteAddress(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	aid, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if aid > 0 {
		p.accountSrv.AddressDelete(c, cid, uint(aid))
	}
	c.Redirect(http.StatusFound, "/profile/addresses")
}

// UpdateAddress edits an existing address (POST /addresses/:id/update).
func (p PublicHandler) UpdateAddress(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	aid, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if aid == 0 {
		c.Redirect(http.StatusFound, "/profile/addresses")
		return
	}

	var req requests.StoreAddressRequest
	_ = c.Request.ParseForm()
	if err := c.ShouldBind(&req); err != nil {
		errors.Init()
		errors.SetErrors(c, p.dep.I18nBundle, err)
		sessions.Set(c, "errors", errors.ToString())
		c.Redirect(http.StatusFound, "/profile/addresses")
		return
	}

	if e := p.accountSrv.AddressUpdate(c, cid, uint(aid), req.ReceiverName, req.ReceiverMobile, req.ReceiverAddress, req.ReceiverPostalCode); e.Code != 0 {
		sessions.Set(c, "message", e.DisplayMessage)
	} else {
		sessions.Set(c, "message", "آدرس با موفقیت ویرایش شد.")
	}
	c.Redirect(http.StatusFound, "/profile/addresses")
}

// ShowProfileReturns renders the customer's returned-order requests.
func (p PublicHandler) ShowProfileReturns(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	orders, _ := p.accountSrv.ReturnedOrders(c, cid)

	data := p.profileShellData(c)
	data["TITLE"] = "درخواست مرجوعی"
	data["ACTIVE"] = "returns"
	data["ORDERS"] = customerRes.ToCustomerOrders(orders).Data
	response.CustomerRender(c, http.StatusOK, "profile_returns", data)
}

// ---------------- coupons ----------------

func (p PublicHandler) CouponApply(c *gin.Context) {
	back := c.Request.Referer()
	if back == "" {
		back = "/checkout/shipping"
	}
	code := c.PostForm("code")
	if code == "" {
		c.Redirect(http.StatusFound, back)
		return
	}
	customer, ok := helpers.GetAuthUser(c)
	if !ok || customer.ID == 0 {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	itemsTotal := int64(customer.Cart.CartItem.TotalSalePrice)
	productIDs := make([]uint, 0, len(customer.Cart.CartItem.Data))
	for _, it := range customer.Cart.CartItem.Data {
		productIDs = append(productIDs, it.ProductID)
	}
	ctx := account.CouponContext{
		ItemsTotal:   itemsTotal,
		CustomerID:   customer.ID,
		ProductIDs:   productIDs,
		IsFirstOrder: p.accountSrv.CustomerOrderCount(c, customer.ID) == 0,
	}
	coupon, discount, freeShipping, err := p.accountSrv.CouponValidate(c, code, ctx)
	if err.Code != 0 {
		sessions.Set(c, "message", "کد تخفیف معتبر نیست یا شرایط آن برقرار نیست.")
		c.Redirect(http.StatusFound, back)
		return
	}
	sessions.Set(c, "coupon_code", coupon.Code)
	sessions.Set(c, "coupon_id", strconv.FormatUint(uint64(coupon.ID), 10))
	sessions.Set(c, "coupon_discount", strconv.FormatInt(discount, 10))
	if freeShipping {
		sessions.Set(c, "coupon_free_shipping", "1")
	} else {
		sessions.Set(c, "coupon_free_shipping", "")
	}
	sessions.Set(c, "message", "کد تخفیف اعمال شد.")
	c.Redirect(http.StatusFound, back)
}

func (p PublicHandler) CouponRemove(c *gin.Context) {
	back := c.Request.Referer()
	if back == "" {
		back = "/checkout/shipping"
	}
	sessions.Set(c, "coupon_code", "")
	sessions.Set(c, "coupon_id", "")
	sessions.Set(c, "coupon_discount", "")
	sessions.Set(c, "coupon_free_shipping", "")
	c.Redirect(http.StatusFound, back)
}

// ---------------- compare (client-side, localStorage) ----------------

func (p PublicHandler) Compare(c *gin.Context) {
	response.CustomerRender(c, http.StatusOK, "compare", gin.H{
		"TITLE": "مقایسه محصولات",
	})
}

// ---------------- order actions ----------------

func (p PublicHandler) OrderCancel(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	oid := formUint(c, "order_id")
	if err := p.accountSrv.OrderCancel(c, cid, oid); err.Code != 0 {
		sessions.Set(c, "message", "امکان لغو این سفارش وجود ندارد.")
	} else {
		sessions.Set(c, "message", "سفارش لغو شد.")
	}
	c.Redirect(http.StatusFound, c.Request.Referer())
}

func (p PublicHandler) OrderReturn(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	oid := formUint(c, "order_id")
	if err := p.accountSrv.OrderReturnRequest(c, cid, oid); err.Code != 0 {
		sessions.Set(c, "message", "امکان ثبت درخواست مرجوعی وجود ندارد.")
	} else {
		sessions.Set(c, "message", "درخواست مرجوعی ثبت شد.")
	}
	c.Redirect(http.StatusFound, c.Request.Referer())
}
