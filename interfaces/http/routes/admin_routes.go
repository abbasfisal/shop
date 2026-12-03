package routes

import (
	"fmt"
	"os"
	accountUseCase "shop/application/usecases/account"
	"shop/application/usecases/attribute"
	attributeValue "shop/application/usecases/attribute_value"
	"shop/application/usecases/auth"
	"shop/application/usecases/banner"
	"shop/application/usecases/brand"
	"shop/application/usecases/category"
	"shop/application/usecases/customer"
	"shop/application/usecases/dashboard"
	"shop/application/usecases/fee"
	homeCategoryUseCase "shop/application/usecases/home_category"
	order "shop/application/usecases/order"
	"shop/application/usecases/pricing"
	"shop/application/usecases/product"
	sliders "shop/application/usecases/product_slider"
	"shop/application/usecases/setting"
	siteBanner "shop/application/usecases/site_banner"
	"shop/application/usecases/story"
	"shop/bootstrap"
	"shop/infrastructure/database/postgres"
	accountRepository "shop/infrastructure/repositories/account"
	attributeRepository "shop/infrastructure/repositories/attribute"
	attributeValueRepository "shop/infrastructure/repositories/attribute_value"
	authRepository "shop/infrastructure/repositories/auth"
	bannerRepository "shop/infrastructure/repositories/banner"
	brandRepository "shop/infrastructure/repositories/brand"
	categoryRepository "shop/infrastructure/repositories/category"
	customerRepository "shop/infrastructure/repositories/customer"
	dashboardRepository "shop/infrastructure/repositories/dashboard"
	feeRepository "shop/infrastructure/repositories/fee"
	homeCategoryRepository "shop/infrastructure/repositories/home_category"
	orderRepository "shop/infrastructure/repositories/order"
	productRepository "shop/infrastructure/repositories/product"
	sliderRepository "shop/infrastructure/repositories/product_slider"
	settingRepository "shop/infrastructure/repositories/setting"
	siteBannerRepository "shop/infrastructure/repositories/site_banner"
	storyRepository "shop/infrastructure/repositories/story"
	AdminHandler "shop/interfaces/http/handlers/admin"
	"shop/interfaces/http/middleware"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/hibiken/asynqmon"
	"golang.org/x/time/rate"
)

func SetAdminRoutes(r *gin.Engine, dep *bootstrap.Dependencies) {

	authRepo := authRepository.NewAuthenticateRepository(postgres.Get())
	authSrv := auth.NewAuthenticateService(authRepo)

	categoryRepo := categoryRepository.NewCategoryRepository(postgres.Get())
	categorySrv := category.NewCategoryService(categoryRepo)

	productRepo := productRepository.NewProductRepository(postgres.Get())
	pricingSvc := pricing.NewPricingService(productRepo)
	productSrv := product.NewProductService(productRepo, pricingSvc)

	attributeRep := attributeRepository.NewAttributeRepository(postgres.Get())
	attributeSrv := attribute.NewAttributeService(attributeRep)

	attributeValueRepo := attributeValueRepository.NewAttributeRepository(postgres.Get())
	attributeValueSrv := attributeValue.NewAttributeValueService(attributeValueRepo)

	brandRepo := brandRepository.NewBrandRepository(postgres.Get())
	brandSrv := brand.NewBrandService(brandRepo)

	customerRepo := customerRepository.NewCustomerRepository(postgres.Get())
	customerSrv := customer.NewCustomerService(customerRepo)

	orderRepo := orderRepository.NewOrderRepository(postgres.Get())
	orderSrv := order.NewOrderService(orderRepo)

	dashboardSrv := dashboard.NewDashboardService(dashboardRepository.NewDashboardRepository(postgres.Get()))

	bannerSrv := banner.NewBannerService(bannerRepository.NewBannerRepository(postgres.Get()))
	siteBannerSrv := siteBanner.NewSiteBannerService(siteBannerRepository.NewSiteBannerRepository(postgres.Get()))

	sliderSrv := sliders.NewProductSliderService(sliderRepository.NewProductSliderRepository(postgres.Get()))

	feeSrv := fee.NewFeeRateService(feeRepository.NewFeeRateRepository(postgres.Get()))
	accountSrv := accountUseCase.NewAccountService(accountRepository.NewAccountRepository(postgres.Get()))

	homeCategorySrv := homeCategoryUseCase.NewHomeCategoryService(homeCategoryRepository.NewHomeCategoryRepository(postgres.Get()))

	storySrv := story.NewStoryService(storyRepository.NewStoryRepository(postgres.Get()))
	settingSrv := setting.NewSettingService(settingRepository.NewSettingRepository(postgres.Get()))

	adminHlr := AdminHandler.NewAdminHandler(authSrv, categorySrv, productSrv, attributeSrv, attributeValueSrv, brandSrv, customerSrv, orderSrv, feeSrv, dashboardSrv, bannerSrv, siteBannerSrv, sliderSrv, accountSrv, homeCategorySrv, storySrv, settingSrv, dep)

	// rate limiter
	limiter := middleware.NewRateLimiter(rate.Every(time.Minute), 5)

	guestGrp := r.Group("/")
	guestGrp.Use(middleware.IsGuest, limiter.Middleware())
	{
		guestGrp.GET("/admins/login", adminHlr.ShowLogin)
		guestGrp.POST("/admins/login", adminHlr.PostLogin)
	}

	authGrp := r.Group("/")
	authGrp.Use(middleware.IsAdmin)
	{

		//----- asynq monitor panel
		h := asynqmon.New(asynqmon.Options{
			RootPath:     "/admins/monitoring",
			RedisConnOpt: asynq.RedisClientOpt{Addr: fmt.Sprintf(":%s", os.Getenv("REDIS_PORT"))},
		})
		authGrp.Any(h.RootPath()+"/*any", gin.WrapH(h))
		//--------------------------------------------------------

		authGrp.GET("/starter", func(c *gin.Context) {
			c.HTML(200, "starter", nil)
			return
		})

		authGrp.GET("/admins/home", adminHlr.ShowHome)

		//categories
		authGrp.GET("/admins/categories", adminHlr.IndexCategory)
		authGrp.GET("/admins/categories/create", adminHlr.CreateCategory)
		authGrp.POST("/admins/categories", adminHlr.StoreCategory)
		authGrp.GET("/admins/categories/:id", adminHlr.ShowCategory)
		authGrp.GET("/admins/categories/:id/edit", adminHlr.EditCategory)
		authGrp.POST("/admins/categories/:id", adminHlr.UpdateCategory)
		authGrp.GET("/admins/categories/:id/products", adminHlr.CategoryProducts)

		//attributes
		authGrp.GET("/admins/attributes", adminHlr.IndexAttribute)
		authGrp.GET("/admins/attributes/create", adminHlr.CreateAttribute)
		authGrp.POST("/admins/attributes", adminHlr.StoreAttribute)
		authGrp.GET("/admins/attributes/:id/edit", adminHlr.ShowAttribute)
		authGrp.POST("/admins/attributes/:id", adminHlr.UpdateAttribute)
		authGrp.GET("/admins/attributes/:id/activate", adminHlr.ToggleAttributeActive)
		authGrp.GET("/admins/attributes/:id/delete", adminHlr.DeleteAttribute)

		authGrp.GET("/admins/get-attributes/:catID", adminHlr.GetAttributesByCategoryID)
		// JSON feed for the product create/edit combination builder (ajax)
		authGrp.GET("/admins/api/attributes", adminHlr.GetAttributesJSON)
		// JSON feed for the slider product picker (ajax search)
		authGrp.GET("/admins/api/products", adminHlr.SearchProductsJSON)

		//attribute-values
		authGrp.GET("/admins/attribute-values", adminHlr.IndexAttributeValues)
		authGrp.GET("/admins/attribute-values/create", adminHlr.CreateAttributeValues)
		authGrp.POST("/admins/attribute-values", adminHlr.StoreAttributeValues)

		authGrp.GET("/admins/attribute/values/:id/show", adminHlr.ShowAttributeValues) //show attribute-values of an attribute
		authGrp.GET("/admins/attribute-values/:id/edit", adminHlr.EditAttributeValues)
		authGrp.POST("/admins/attribute-values/:id/edit", adminHlr.UpdateAttributeValues)
		authGrp.GET("/admins/attribute-values/:id/activate", adminHlr.ToggleAttributeValueActive)
		authGrp.GET("/admins/attribute-values/:id/delete", adminHlr.DeleteAttributeValue)
		///admins/attributes-values/{{.ID}}/edit

		//products
		authGrp.GET("/admins/products", adminHlr.IndexProduct)
		authGrp.GET("/admins/products/create", adminHlr.CreateProduct)

		authGrp.POST("/admins/products", adminHlr.StoreProduct)
		authGrp.GET("/admins/products/:id", adminHlr.ShowProduct)
		authGrp.GET("/admins/products/:id/edit", adminHlr.EditProduct)
		authGrp.POST("/admins/products/:id", adminHlr.UpdateProduct)

		authGrp.GET("/admins/products/:id/add-feature", adminHlr.CreateProductFeature)
		authGrp.POST("/admins/products/:id/add-feature", adminHlr.StoreProductFeature)
		authGrp.GET("/admins/products/:id/show-feature", adminHlr.ShowProductFeature)
		authGrp.GET("/admins/products/:id/delete-feature/:featureID", adminHlr.DeleteProductFeature)
		authGrp.GET("/admins/products/:id/edit-feature/:featureID", adminHlr.EditProductFeature)
		authGrp.POST("/admins/products/:id/update-feature/:featureID", adminHlr.UpdateProductFeature)

		authGrp.GET("/admins/products/:id/show-gallery", adminHlr.ShowProductGallery)
		authGrp.GET("/admins/products/images/:id/delete", adminHlr.DeleteProductImage)
		authGrp.POST("/admins/products/:id/add-images", adminHlr.UploadProductImages)

		//product-attribute
		authGrp.GET("/admins/products-attributes/:id/delete", adminHlr.DeleteProductAttribute)
		authGrp.GET("/admins/products/:id/add-attributes", adminHlr.ProductsAddAttributes)
		authGrp.POST("/admins/products/:id/add-attributes", adminHlr.StoreProductsAddAttributes)
		//product-inventory
		authGrp.GET("/admins/products/:id/add-inventory", adminHlr.ShowProductInventory)
		authGrp.POST("/admins/products/:id/add-inventory", adminHlr.StoreProductInventory)
		authGrp.GET("/admins/product-inventory-attributes/:id/delete", adminHlr.DeleteProductInventoryAttribute)
		authGrp.GET("/admins/inventories/:id/delete", adminHlr.DeleteInventory)
		authGrp.POST("/admins/inventories/:id/append-attributes", adminHlr.AppendAttribute)
		authGrp.POST("/admins/inventories/:id/update-quantity", adminHlr.UpdateQuantity)
		//brand
		authGrp.GET("/admins/brands", adminHlr.IndexBrand)
		authGrp.GET("/admins/brands/create", adminHlr.ShowCreateBrand)
		authGrp.POST("/admins/brands/create", adminHlr.StoreBrand)
		authGrp.GET("/admins/brands/:id", adminHlr.ShowBrand)
		authGrp.GET("/admins/brands/:id/edit", adminHlr.EditBrand)
		authGrp.GET("/admins/brands/:id/products", adminHlr.BrandProducts)
		authGrp.POST("/admins/brands/:id/edit", adminHlr.UpdateBrand)

		//customer
		authGrp.GET("/admins/customers", adminHlr.IndexCustomer)
		authGrp.GET("/admins/customers/:id", adminHlr.ShowCustomer)
		authGrp.GET("/admins/customers/:id/edit", adminHlr.EditCustomer)
		authGrp.POST("/admins/customers/:id", adminHlr.UpdateCustomer)
		authGrp.POST("/admins/customers/:id/toggle", adminHlr.ToggleCustomer)
		authGrp.POST("/admins/customers/:id/delete", adminHlr.DeleteCustomer)

		// coupons
		authGrp.GET("/admins/coupons", adminHlr.IndexCoupons)
		authGrp.GET("/admins/coupons/create", adminHlr.CreateCoupon)
		authGrp.POST("/admins/coupons", adminHlr.StoreCoupon)
		authGrp.GET("/admins/coupons/:id/edit", adminHlr.EditCoupon)
		authGrp.POST("/admins/coupons/:id", adminHlr.UpdateCoupon)
		authGrp.POST("/admins/coupons/:id/toggle", adminHlr.ToggleCoupon)
		authGrp.POST("/admins/coupons/:id/delete", adminHlr.DeleteCoupon)

		//order fees (shipping / packaging tariffs)
		feesGrp := authGrp.Group("/admins/fees")
		{
			feesGrp.GET("/:kind", adminHlr.IndexFee)
			feesGrp.GET("/:kind/create", adminHlr.CreateFee)
			feesGrp.POST("/:kind", adminHlr.StoreFee)
			feesGrp.GET("/:kind/:id/edit", adminHlr.EditFee)
			feesGrp.POST("/:kind/:id", adminHlr.UpdateFee)
			feesGrp.POST("/:kind/:id/delete", adminHlr.DeleteFee)
		}

		//order
		authGrp.GET("/admins/orders", adminHlr.IndexOrders)
		authGrp.GET("/admins/orders/:id/details", adminHlr.ShowOrder)
		authGrp.POST("/admins/orders/:id/update-status", adminHlr.EditOrder)

		//banner
		authGrp.GET("/admins/banners", adminHlr.IndexBanner)
		authGrp.GET("/admins/banners/create", adminHlr.CreateBanner)
		authGrp.POST("/admins/banners", adminHlr.StoreBanner)
		authGrp.GET("/admins/banners/:id/edit", adminHlr.EditBanner)
		authGrp.POST("/admins/banners/:id", adminHlr.UpdateBanner)
		authGrp.POST("/admins/banners/:id/delete", adminHlr.DeleteBanner)

		//site banners (بنر هدر)
		authGrp.GET("/admins/site-banners", adminHlr.IndexSiteBanner)
		authGrp.GET("/admins/site-banners/create", adminHlr.CreateSiteBanner)
		authGrp.POST("/admins/site-banners", adminHlr.StoreSiteBanner)
		authGrp.GET("/admins/site-banners/:id/edit", adminHlr.EditSiteBanner)
		authGrp.POST("/admins/site-banners/:id", adminHlr.UpdateSiteBanner)
		authGrp.POST("/admins/site-banners/:id/delete", adminHlr.DeleteSiteBanner)

		//product sliders (homepage)
		authGrp.GET("/admins/sliders", adminHlr.IndexProductSlider)
		authGrp.GET("/admins/sliders/create", adminHlr.CreateProductSlider)
		authGrp.POST("/admins/sliders", adminHlr.StoreProductSlider)
		authGrp.GET("/admins/sliders/:id/edit", adminHlr.EditProductSlider)
		authGrp.POST("/admins/sliders/:id", adminHlr.UpdateProductSlider)
		authGrp.POST("/admins/sliders/:id/delete", adminHlr.DeleteProductSlider)
		// dynamic management: enable/disable + add/remove products
		authGrp.POST("/admins/sliders/:id/status", adminHlr.ToggleProductSliderStatus)
		authGrp.POST("/admins/sliders/:id/products", adminHlr.AddProductToSlider)
		authGrp.POST("/admins/sliders/:id/products/:productID/delete", adminHlr.RemoveProductFromSlider)

		// homepage overview (mockup) + curated category circles
		authGrp.GET("/admins/home-sections", adminHlr.IndexHomeSections)
		authGrp.POST("/admins/home-sections/order", adminHlr.StoreHomeSectionsOrder)
		authGrp.GET("/admins/home-categories", adminHlr.IndexHomeCategories)
		authGrp.POST("/admins/home-categories", adminHlr.StoreHomeCategories)

		// stories (استوری‌های فروشگاه)
		authGrp.GET("/admins/stories", adminHlr.IndexStory)
		authGrp.GET("/admins/stories/create", adminHlr.CreateStory)
		authGrp.POST("/admins/stories", adminHlr.StoreStory)
		authGrp.GET("/admins/stories/:id/edit", adminHlr.EditStory)
		authGrp.POST("/admins/stories/:id", adminHlr.UpdateStory)
		authGrp.POST("/admins/stories/:id/status", adminHlr.ToggleStoryStatus)
		authGrp.POST("/admins/stories/:id/delete", adminHlr.DeleteStory)
		authGrp.POST("/admins/stories/settings", adminHlr.ToggleStoriesEnabled)

	}

}
