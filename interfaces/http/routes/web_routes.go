package routes

import (
	accountUseCase "shop/application/usecases/account"
	bannerUseCase "shop/application/usecases/banner"
	feeUseCase "shop/application/usecases/fee"
	"shop/application/usecases/home"
	sliderUseCase "shop/application/usecases/product_slider"
	"shop/application/usecases/setting"
	siteBannerUseCase "shop/application/usecases/site_banner"
	"shop/application/usecases/story"
	"shop/bootstrap"
	"shop/infrastructure/database/postgres"
	"shop/infrastructure/events"
	accountRepository "shop/infrastructure/repositories/account"
	bannerRepository "shop/infrastructure/repositories/banner"
	feeRepository "shop/infrastructure/repositories/fee"
	mysqlRepo "shop/infrastructure/repositories/home"
	sliderRepository "shop/infrastructure/repositories/product_slider"
	searchQueryRepository "shop/infrastructure/repositories/search_query"
	settingRepository "shop/infrastructure/repositories/setting"
	siteBannerRepository "shop/infrastructure/repositories/site_banner"
	storyRepository "shop/infrastructure/repositories/story"
	PublicHandler "shop/interfaces/http/handlers/web"
	"shop/interfaces/http/middleware"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func SetPublic(r *gin.Engine, dep *bootstrap.Dependencies, eventManager *events.EventManager) {
	// note: we need to access to the eventManager in everywhere like repo , service
	repo := mysqlRepo.NewHomeRepository(dep, eventManager)
	accountSrv := accountUseCase.NewAccountService(accountRepository.NewAccountRepository(postgres.Get()))

	//home service
	storySrv := story.NewStoryService(storyRepository.NewStoryRepository(postgres.Get()))
	settingSrv := setting.NewSettingService(settingRepository.NewSettingRepository(postgres.Get()))
	homeSrv := home.NewHomeService(dep, repo, accountSrv, eventManager, storySrv, settingSrv)

	//--- [Global Middleware]
	publicLimiter := middleware.NewRateLimiter(rate.Every(time.Minute), 60)
	limiter := middleware.NewRateLimiter(rate.Every(time.Minute), 5) // use for specific routes

	r.Use(middleware.LoadMenu(homeSrv)) //load menu by LoadMenu middleware
	r.Use(middleware.CheckUserAuth())   //set `auth` key in context if user was existed in database
	r.Use(publicLimiter.Middleware())
	//----

	// promotion banners + homepage product sliders (storefront feed)
	bannerSrv := bannerUseCase.NewBannerService(bannerRepository.NewBannerRepository(postgres.Get()))
	siteBannerSrv := siteBannerUseCase.NewSiteBannerService(siteBannerRepository.NewSiteBannerRepository(postgres.Get()))
	sliderSrv := sliderUseCase.NewProductSliderService(sliderRepository.NewProductSliderRepository(postgres.Get()))
	feeSrv := feeUseCase.NewFeeRateService(feeRepository.NewFeeRateRepository(postgres.Get()))

	searchQueryRepo := searchQueryRepository.NewSearchQueryRepository(postgres.Get())

	publicHdl := PublicHandler.NewPublicHandler(homeSrv, bannerSrv, siteBannerSrv, sliderSrv, feeSrv, accountSrv, searchQueryRepo, storySrv, dep)

	r.GET("/", publicHdl.HomePage)
	r.GET("/home2", publicHdl.HomePage2)
	r.GET("/story/:id", publicHdl.ShowStory)                              // standalone story viewer (video + product)
	r.GET("/product/:product_sku/:product_slug", publicHdl.SingleProduct) //show single product
	r.GET("/search", publicHdl.SearchProducts)                            //free-text results: /search?q=... (paginated list)
	r.GET("/search/:category_slug", publicHdl.ShowProductsByCategory)     //show products by category
	r.GET("/sliders/:slug", publicHdl.SliderCatalog)                      //catalog page of one product slider
	r.GET("/checkout/payment/verify", publicHdl.VerifyPayment)            //payment callback url

	r.GET("/tsearch", publicHdl.SearchProductByTypesence) //search product with typesence
	r.GET("/tsearch/show", publicHdl.ShowTypeSenceForm)   //show typesence html form
	r.GET("/compare", publicHdl.Compare)                  //client-side product comparison

	// SEO: robots.txt + sitemap.xml
	r.GET("/robots.txt", publicHdl.Robots)
	r.GET("/sitemap.xml", publicHdl.Sitemap)

	publicAuthGrp := r.RouterGroup
	customerRoute := r.RouterGroup
	customerRoute.Use(limiter.Middleware(), middleware.CheckCustomerSessionID())
	{
		customerRoute.GET("/login", publicHdl.ShowLogin)
		customerRoute.POST("/login", publicHdl.PostLogin)
		customerRoute.GET("/verify", publicHdl.ShowVerifyOtp)
		customerRoute.POST("/verify", publicHdl.PostVerifyOtp)
		customerRoute.GET("/resend-otp", publicHdl.ResendOtp)
	}

	publicAuthGrp.Use(middleware.CustomerMustLogin())
	{
		publicAuthGrp.GET("/logout", publicHdl.LogOut)
		publicAuthGrp.GET("/profile", publicHdl.ShowProfile)
		publicAuthGrp.GET("/profile/edit", publicHdl.EditProfile)
		publicAuthGrp.POST("/profile/edit", publicHdl.UpdateProfile)
		// new profile tabs (Home6 design)
		publicAuthGrp.GET("/profile/comments", publicHdl.ShowProfileComments)
		publicAuthGrp.GET("/profile/addresses", publicHdl.ShowProfileAddresses)
		publicAuthGrp.GET("/profile/gift-cards", publicHdl.ShowProfileGiftCards)
		publicAuthGrp.GET("/profile/notifications", publicHdl.ShowProfileNotifications)
		publicAuthGrp.GET("/profile/history", publicHdl.ShowProfileHistory)

		publicAuthGrp.POST("/add-to-cart", publicHdl.AddToCart)            //insert
		publicAuthGrp.GET("/checkout/cart", publicHdl.Cart)                //get-all
		publicAuthGrp.POST("/cart/increment", publicHdl.CartItemIncrement) //+
		publicAuthGrp.POST("/cart/decrement", publicHdl.CartItemDecrement) //-
		publicAuthGrp.POST("/cart/remove", publicHdl.RemoveCartItem)       //delete

		publicAuthGrp.GET("/checkout/shipping", publicHdl.Shipping)    //shipping
		publicAuthGrp.POST("/addresses/store", publicHdl.StoreAddress) //store address

		publicAuthGrp.POST("/checkout/payment", publicHdl.Payment) //payment

		//-- orders
		publicAuthGrp.GET("/orders", publicHdl.ShowOrderList)
		publicAuthGrp.GET("/orders/detail/:order_number", publicHdl.ShowOrderDetails)
		publicAuthGrp.POST("/orders/cancel", publicHdl.OrderCancel)
		publicAuthGrp.POST("/orders/return", publicHdl.OrderReturn)

		//-- wishlist
		publicAuthGrp.GET("/wishlist", publicHdl.ShowWishlist)
		publicAuthGrp.POST("/wishlist/add", publicHdl.WishlistAdd)
		publicAuthGrp.POST("/wishlist/remove", publicHdl.WishlistRemove)

		//-- reviews
		publicAuthGrp.POST("/reviews", publicHdl.AddReview)

		//-- addresses
		publicAuthGrp.POST("/addresses/:id/delete", publicHdl.DeleteAddress)
		publicAuthGrp.POST("/addresses/:id/update", publicHdl.UpdateAddress)

		//-- returns
		publicAuthGrp.GET("/profile/returns", publicHdl.ShowProfileReturns)

		//-- coupons
		publicAuthGrp.POST("/coupon/apply", publicHdl.CouponApply)
		publicAuthGrp.POST("/coupon/remove", publicHdl.CouponRemove)

	}

	guestGrp := r.Group("/")
	guestGrp.Use(middleware.IsGuest)
	{
	}
}
