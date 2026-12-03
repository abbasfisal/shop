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
	"strconv"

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
	summary = safeSummary(summary)

	response.CustomerRender(c, http.StatusOK, "profile_page", gin.H{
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
	if s == nil || s.Wishlist == nil {
		return &responses.HomeProducts{}
	}
	return s.Wishlist
}

func summaryFrequent(s *account.ProfileSummary) interface{} {
	if s == nil || s.Frequent == nil {
		return &responses.HomeProducts{}
	}
	return s.Frequent
}

func summaryRecent(s *account.ProfileSummary) interface{} {
	if s == nil || s.Recent == nil {
		return &responses.HomeProducts{}
	}
	return s.Recent
}

func summaryComments(s *account.ProfileSummary) interface{} {
	if s == nil || s.Comments == nil {
		return &responses.ProfileComments{}
	}
	return s.Comments
}

func summaryMenu(s *account.ProfileSummary) interface{} {
	if s == nil || s.Menu == nil {
		return responses.DefaultProfileMenu()
	}
	return s.Menu
}

// safeSummary guarantees a non-nil summary whose rail blocks are non-nil, so
// templates can dereference .SUMMARY.Wishlist.Data without guarding.
func safeSummary(s *account.ProfileSummary) *account.ProfileSummary {
	if s != nil && s.Wishlist != nil && s.Recent != nil {
		return s
	}
	out := &account.ProfileSummary{}
	if s != nil {
		*out = *s
	}
	if out.Wishlist == nil {
		out.Wishlist = &responses.HomeProducts{}
	}
	if out.Recent == nil {
		out.Recent = &responses.HomeProducts{}
	}
	if out.Frequent == nil {
		out.Frequent = &responses.HomeProducts{}
	}
	if out.Comments == nil {
		out.Comments = &responses.ProfileComments{}
	}
	if out.Menu == nil {
		out.Menu = responses.DefaultProfileMenu()
	}
	return out
}

// ShowProfileComments renders the customer's own reviews (دیدگاه‌ها) with the
// new profile shell.
func (p PublicHandler) ShowProfileComments(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	summary, _ := p.accountSrv.ProfileSummary(c, cid)

	data := p.profileShellData(c)
	data["TITLE"] = "دیدگاه‌ها"
	data["ACTIVE"] = "comments"
	data["COMMENTS"] = summaryComments(summary)
	response.CustomerRender(c, http.StatusOK, "profile_page", data)
}

// ShowProfileAddresses renders the customer's addresses (آدرس‌ها) with the new
// profile shell (add / edit / delete).
func (p PublicHandler) ShowProfileAddresses(c *gin.Context) {
	cid, ok := currentCustomerID(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	addresses, _ := p.accountSrv.AddressList(c, cid)

	data := p.profileShellData(c)
	data["TITLE"] = "آدرس‌ها"
	data["ACTIVE"] = "addresses"
	data["ADDRESSES"] = addresses
	response.CustomerRender(c, http.StatusOK, "profile_page", data)
}

// ShowProfileGiftCards renders the gift-card placeholder page (کارت‌های هدیه).
func (p PublicHandler) ShowProfileGiftCards(c *gin.Context) {
	response.CustomerRender(c, http.StatusOK, "profile_page", gin.H{
		"TITLE":        "کارت‌های هدیه",
		"ACTIVE":       "giftcards",
		"PROFILE_MENU": summaryMenu(nil),
		"MEDIA_PATH":   util.GetProductStoragePath(),
	})
}

// ShowProfileNotifications renders the notification placeholder page (پیغام‌ها).
func (p PublicHandler) ShowProfileNotifications(c *gin.Context) {
	response.CustomerRender(c, http.StatusOK, "profile_page", gin.H{
		"TITLE":        "پیغام‌ها",
		"ACTIVE":       "notifications",
		"PROFILE_MENU": summaryMenu(nil),
		"MEDIA_PATH":   util.GetProductStoragePath(),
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

	response.CustomerRender(c, http.StatusOK, "profile_page", gin.H{
		"TITLE":        "بازدیدهای اخیر",
		"ACTIVE":       "history",
		"RECENT":       summaryRecent(summary),
		"PROFILE_MENU": summaryMenu(summary),
		"MEDIA_PATH":   util.GetProductStoragePath(),
	})
}

func (p PublicHandler) EditProfile(c *gin.Context) {
	cid, _ := currentCustomerID(c)
	response.CustomerRender(c, http.StatusOK, "profile_page",
		gin.H{
			"TITLE":        "ویرایش پروفایل",
			"ACTIVE":       "edit_profile",
			"PROFILE_MENU": summaryMenu(nil),
			"ORDERSTAT":    summaryOrderStats(profileSummaryOrNil(p, c, cid)),
			"MEDIA_PATH":   util.GetProductStoragePath(),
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

	id := p.homeSrv.StoreAddress(c, &req)
	if id > 0 {
		// auto-select the freshly added address for the current checkout
		sessions.Set(c, "selected_address_id", strconv.FormatUint(uint64(id), 10))
		sessions.Set(c, "message", "آدرس با موفقیت ثبت شد.")
	}

	c.Redirect(http.StatusFound, c.Request.Referer())
	return
}
