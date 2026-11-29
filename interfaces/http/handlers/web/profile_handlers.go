package handlers

import (
	"fmt"
	"net/http"
	responses "shop/application/dto/admin"
	"shop/application/usecases/account"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/interfaces/http/requests/web"
	"shop/interfaces/http/response"
	"shop/pkg/errors"
	"shop/pkg/old"
	"shop/pkg/sessions"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
)

func (p PublicHandler) ShowProfile(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	summary, err := p.accountSrv.ProfileSummary(c, cid)
	if err.Code != 0 {
		summary = nil
	}

	response.CustomerRender(c, http.StatusFound, "customer_profile", gin.H{
		"TITLE":        "مدیریت پروفایل",
		"ACTIVE":       "profile",
		"SUMMARY":      summary,
		"ADDRESSES":    summaryAddresses(summary),
		"ORDERSTAT":    summaryOrderStats(summary),
		"WISHLIST":     summaryWishlist(summary),
		"FREQUENT":     summaryFrequent(summary),
		"RECENT":       summaryRecent(summary),
		"COMMENTS":     summaryComments(summary),
		"PROFILE_MENU": summaryMenu(summary),
		"MEDIA_PATH":   util.GetProductStoragePath(),
	})
	return
}

// The helpers below keep the template contract flat (a nil summary must never
// break template execution).

func summaryAddresses(s *account.ProfileSummary) []entities.Address {
	if s == nil {
		return nil
	}
	return s.Addresses
}

func summaryOrderStats(s *account.ProfileSummary) interface{} {
	if s == nil {
		return nil
	}
	return responses.ToProfileOrderStatuses(s.OrderCounts)
}

func summaryWishlist(s *account.ProfileSummary) interface{} {
	if s == nil {
		return nil
	}
	return s.Wishlist
}

func summaryFrequent(s *account.ProfileSummary) interface{} {
	if s == nil {
		return nil
	}
	return s.Frequent
}

func summaryRecent(s *account.ProfileSummary) interface{} {
	if s == nil {
		return nil
	}
	return s.Recent
}

func summaryComments(s *account.ProfileSummary) interface{} {
	if s == nil {
		return nil
	}
	return s.Comments
}

func summaryMenu(s *account.ProfileSummary) interface{} {
	if s == nil {
		return nil
	}
	return s.Menu
}

// ShowProfileComments renders the customer's own reviews (دیدگاه‌ها).
func (p PublicHandler) ShowProfileComments(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	summary, _ := p.accountSrv.ProfileSummary(c, cid)

	response.CustomerRender(c, http.StatusOK, "customer_profile_comments", gin.H{
		"TITLE":        "دیدگاه‌ها",
		"ACTIVE":       "comments",
		"COMMENTS":     summaryComments(summary),
		"PROFILE_MENU": summaryMenu(summary),
		"MEDIA_PATH":   util.GetProductStoragePath(),
	})
}

// ShowProfileAddresses renders the customer's addresses (آدرس‌ها).
func (p PublicHandler) ShowProfileAddresses(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	addresses, _ := p.accountSrv.AddressList(c, cid)

	response.CustomerRender(c, http.StatusOK, "customer_profile_addresses", gin.H{
		"TITLE":        "آدرس‌ها",
		"ACTIVE":       "addresses",
		"ADDRESSES":    addresses,
		"PROFILE_MENU": summaryMenu(nil),
	})
}

// ShowProfileGiftCards renders the gift-card placeholder page (کارت‌های هدیه).
func (p PublicHandler) ShowProfileGiftCards(c *gin.Context) {
	response.CustomerRender(c, http.StatusOK, "customer_profile_giftcards", gin.H{
		"TITLE":        "کارت‌های هدیه",
		"ACTIVE":       "giftcards",
		"PROFILE_MENU": summaryMenu(nil),
	})
}

// ShowProfileNotifications renders the notification placeholder page (پیغام‌ها).
func (p PublicHandler) ShowProfileNotifications(c *gin.Context) {
	response.CustomerRender(c, http.StatusOK, "customer_profile_notifications", gin.H{
		"TITLE":        "پیغام‌ها",
		"ACTIVE":       "notifications",
		"PROFILE_MENU": summaryMenu(nil),
	})
}

// ShowProfileHistory renders the recently-viewed products (بازدیدهای اخیر).
func (p PublicHandler) ShowProfileHistory(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	summary, _ := p.accountSrv.ProfileSummary(c, cid)

	response.CustomerRender(c, http.StatusOK, "customer_profile_history", gin.H{
		"TITLE":        "بازدیدهای اخیر",
		"ACTIVE":       "history",
		"RECENT":       summaryRecent(summary),
		"PROFILE_MENU": summaryMenu(summary),
		"MEDIA_PATH":   util.GetProductStoragePath(),
	})
}

func (p PublicHandler) EditProfile(c *gin.Context) {
	cid, _ := currentCustomerID(c)
	response.CustomerRender(c, http.StatusFound, "customer_edit_profile",
		gin.H{
			"TITLE":        "ویرایش پروفایل",
			"ACTIVE":       "edit_profile",
			"PROFILE_MENU": summaryMenu(nil),
			"ORDERSTAT":    summaryOrderStats(profileSummaryOrNil(p, c, cid)),
		},
	)
	return
}

// profileSummaryOrNil loads the profile summary for the shared sidebar, or nil.
func profileSummaryOrNil(p PublicHandler, c *gin.Context, cid uint) *account.ProfileSummary {
	if cid == 0 {
		return nil
	}
	summary, err := p.accountSrv.ProfileSummary(c, cid)
	if err.Code != 0 {
		return nil
	}
	return summary
}

func (p PublicHandler) UpdateProfile(c *gin.Context) {
	var req requests.CustomerProfileRequest

	//binding
	bErr := c.ShouldBind(&req)
	if bErr != nil {
		fmt.Println("-- err : -- ", bErr)
		errors.Init()
		errors.SetErrors(c, p.dep.I18nBundle, bErr)
		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())

		c.Redirect(http.StatusFound, c.Request.Referer())
		return
	}

	uErr := p.homeSrv.UpdateProfile(c, &req)
	if uErr.Code > 0 {
		sessions.Set(c, "message", domain_err.UpdateWasFailed)
	}
	sessions.Set(c, "message", domain_err.SuccessfullyUpdated)
	c.Redirect(http.StatusFound, "/profile/edit")
	c.Abort()
	return
}

func (p PublicHandler) StoreAddress(c *gin.Context) {
	var req requests.StoreAddressRequest
	_ = c.Request.ParseForm()
	err := c.ShouldBind(&req)
	if err != nil {

		errors.Init()
		errors.SetErrors(c, p.dep.I18nBundle, err)
		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())

		c.Redirect(http.StatusFound, c.Request.Referer())
		return
	}

	//todo:add validation for postal_code
	if !util.ValidateIRMobile(req.ReceiverMobile) {
		errors.Init()

		errors.Add("receivermobile", domain_err.IRMobileIsInvalid)
		sessions.Set(c, "errors", errors.ToString())

		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())
		c.Redirect(http.StatusFound, c.Request.Referer())
		return
	}

	p.homeSrv.StoreAddress(c, &req)

	c.Redirect(http.StatusFound, c.Request.Referer())
	return
}
