package handlers

import (
	"net/http"
	"strconv"

	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/interfaces/http/response"
	"shop/pkg/helpers"
	"shop/pkg/sessions"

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
		"TITLE":    "علاقه‌مندی‌ها",
		"PRODUCTS": products,
		"ACTIVE":   "wishlist",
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
	c.Redirect(http.StatusFound, "/profile")
}

// ---------------- coupons ----------------

func (p PublicHandler) CouponApply(c *gin.Context) {
	code := c.PostForm("code")
	if code == "" {
		c.Redirect(http.StatusFound, "/checkout/cart")
		return
	}
	// Basic validation only; the discount is stored for display. Full cart
	// recalculation is applied at checkout.
	if _, _, err := p.accountSrv.CouponValidate(c, code, 1); err.Code != 0 {
		sessions.Set(c, "message", "کد تخفیف معتبر نیست.")
		c.Redirect(http.StatusFound, "/checkout/cart")
		return
	}
	sessions.Set(c, "coupon_code", code)
	sessions.Set(c, "message", "کد تخفیف اعمال شد.")
	c.Redirect(http.StatusFound, "/checkout/cart")
}

func (p PublicHandler) CouponRemove(c *gin.Context) {
	sessions.Set(c, "coupon_code", "")
	c.Redirect(http.StatusFound, "/checkout/cart")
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