package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/interfaces/http/requests/admin"
	"shop/interfaces/http/response"
	"shop/pkg/errors"
	"shop/pkg/old"
	"shop/pkg/sessions"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
)

func parseCouponDate(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

func (a *AdminHandler) couponScopes(c *gin.Context, scopeType string) []entities.CouponScope {
	if scopeType == "" || scopeType == "all" {
		return nil
	}
	ids := c.PostFormArray("scope_ids")
	scopes := make([]entities.CouponScope, 0, len(ids))
	for _, raw := range ids {
		for _, part := range strings.Split(raw, ",") {
			id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
			if err == nil && id > 0 {
				scopes = append(scopes, entities.CouponScope{ScopeType: scopeType, ScopeID: uint(id)})
			}
		}
	}
	return scopes
}

func (a *AdminHandler) IndexCoupons(c *gin.Context) {
	coupons, err := a.accountSrv.ListCoupons(c)
	if err.Code != 0 {
		sessions.Set(c, "message", domain_err.InternalServerError)
	}
	response.Render(c, http.StatusOK, "admin_index_coupon", gin.H{
		"TITLE":   "کدهای تخفیف",
		"COUPONS": coupons,
	})
}

func (a *AdminHandler) CreateCoupon(c *gin.Context) {
	response.Render(c, http.StatusOK, "admin_coupon_form", gin.H{
		"TITLE":     "ایجاد کد تخفیف",
		"COUPON":    nil,
		"IS_EDIT":   false,
		"SCOPE_IDS": nil,
	})
}

// couponFormError re-populates the coupon form from the submitted input (via
// the session `olds`) and shows the validation errors, then redirects back.
func (a *AdminHandler) couponFormError(c *gin.Context, bErr error, back string) {
	errors.Init()
	errors.SetFromErrors(bErr)
	sessions.Set(c, "errors", errors.ToString())

	old.Init()
	old.Set(c)
	sessions.Set(c, "olds", old.ToString())

	c.Redirect(http.StatusFound, back)
}

func (a *AdminHandler) StoreCoupon(c *gin.Context) {
	var req requests.CouponRequest
	if bErr := c.ShouldBind(&req); bErr != nil {
		a.couponFormError(c, bErr, "/admins/coupons/create")
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Type = strings.TrimSpace(req.Type)
	if req.ScopeType == "" {
		req.ScopeType = "all"
	}

	coupon := &entities.Coupon{
		Code:               req.Code,
		Type:               req.Type,
		Value:              req.Value,
		MaxDiscount:        req.MaxDiscount,
		MaxUses:            req.MaxUses,
		MaxUsesPerCustomer: req.MaxUsesPerCustomer,
		FirstOrderOnly:     req.FirstOrderOnly,
		ScopeType:          req.ScopeType,
		StartsAt:           parseCouponDate(req.StartsAt),
		EndsAt:             parseCouponDate(req.EndsAt),
		MinOrderAmount:     req.MinOrderAmount,
		Active:             req.Active,
	}
	scopes := a.couponScopes(c, req.ScopeType)

	if err := a.accountSrv.CreateCoupon(c, coupon, scopes); err.Code != 0 {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())
		c.Redirect(http.StatusFound, "/admins/coupons/create")
		return
	}
	sessions.Set(c, "message", domain_err.SuccessfullyCreated)
	c.Redirect(http.StatusFound, "/admins/coupons")
}

func (a *AdminHandler) EditCoupon(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	coupon, err := a.accountSrv.GetCoupon(c, id)
	if err.Code != 0 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, "/admins/coupons")
		return
	}
	scopeIDs := make([]uint, 0, len(coupon.Scopes))
	for _, s := range coupon.Scopes {
		scopeIDs = append(scopeIDs, s.ScopeID)
	}
	response.Render(c, http.StatusOK, "admin_coupon_form", gin.H{
		"TITLE":     "ویرایش کد تخفیف",
		"COUPON":    coupon,
		"IS_EDIT":   true,
		"SCOPE_IDS": scopeIDs,
	})
}

func (a *AdminHandler) UpdateCoupon(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	var req requests.CouponRequest
	if bErr := c.ShouldBind(&req); bErr != nil {
		a.couponFormError(c, bErr, "/admins/coupons/"+c.Param("id")+"/edit")
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Type = strings.TrimSpace(req.Type)
	if req.ScopeType == "" {
		req.ScopeType = "all"
	}

	coupon := &entities.Coupon{
		Code:               req.Code,
		Type:               req.Type,
		Value:              req.Value,
		MaxDiscount:        req.MaxDiscount,
		MaxUses:            req.MaxUses,
		MaxUsesPerCustomer: req.MaxUsesPerCustomer,
		FirstOrderOnly:     req.FirstOrderOnly,
		ScopeType:          req.ScopeType,
		StartsAt:           parseCouponDate(req.StartsAt),
		EndsAt:             parseCouponDate(req.EndsAt),
		MinOrderAmount:     req.MinOrderAmount,
		Active:             req.Active,
	}
	coupon.ID = id
	scopes := a.couponScopes(c, req.ScopeType)

	if err := a.accountSrv.UpdateCoupon(c, coupon, scopes); err.Code != 0 {
		sessions.Set(c, "message", domain_err.UpdateWasFailed)
		c.Redirect(http.StatusFound, "/admins/coupons/"+c.Param("id")+"/edit")
		return
	}
	sessions.Set(c, "message", domain_err.SuccessfullyUpdated)
	c.Redirect(http.StatusFound, "/admins/coupons")
}

func (a *AdminHandler) ToggleCoupon(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	if err := a.accountSrv.ToggleCoupon(c, id); err.Code != 0 {
		sessions.Set(c, "message", domain_err.UpdateWasFailed)
	}
	c.Redirect(http.StatusFound, "/admins/coupons")
}

func (a *AdminHandler) DeleteCoupon(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	if err := a.accountSrv.DeleteCoupon(c, id); err.Code != 0 {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
	} else {
		sessions.Set(c, "message", domain_err.SuccessfullyUpdated)
	}
	c.Redirect(http.StatusFound, "/admins/coupons")
}
