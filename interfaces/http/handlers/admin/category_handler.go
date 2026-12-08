package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"shop/domain/domain_err"
	"shop/infrastructure/messages"
	"shop/interfaces/http/requests/admin"
	"shop/interfaces/http/response"
	"shop/pkg/errors"
	"shop/pkg/old"
	"shop/pkg/sessions"
	"shop/pkg/util"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

//-------------------------------
//		category routes
//-------------------------------

func (a *AdminHandler) IndexCategory(c *gin.Context) {

	categories, err := a.categorySrv.Index(c)

	if err.Code == 400 {
		c.JSON(200, gin.H{
			"data": "empty",
		})
	} else if err.Code == 500 {
		response.Error500(c)
		return
	}
	response.Render(c, 200, "modules/admin/html/admin_index_category", gin.H{
		"TITLE":      "لیست دسته بندی",
		"CATEGORIES": categories,
		"MEDIA_PATH": util.GetCategoryStoragePath(),
		// ?q= → از صفحهٔ نمایش محصول می‌آییم تا دستهٔ موردنظر همان‌جا جستجو شود
		"Q": c.Query("q"),
		// فلش مودال: وقتی ویرایش در مودال با خطا مواجه شد، پس از redirect
		// همان مودال دوباره باز می‌شود (خواندن با Flash یعنی یک‌بار مصرف).
		"MODAL_KIND": sessions.Flash(c, "modal_kind"),
		"MODAL_ID":   sessions.Flash(c, "modal_id"),
	})
	return
}

func (a *AdminHandler) CreateCategory(c *gin.Context) {
	c.Redirect(http.StatusFound, "/admins/categories")
	return
}

func (a *AdminHandler) StoreCategory(c *gin.Context) {
	var req requests.CreateCategoryRequest
	_ = c.Request.ParseForm()
	if err := c.ShouldBind(&req); err != nil {
		errors.Init()
		errors.SetFromErrors(err)

		sessions.Set(c, "errors", errors.ToString())

		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())

		c.Redirect(http.StatusFound, "/admins/categories")
		return
	}

	//slug unique validation
	if ok := a.categorySrv.CheckSlugUniqueness(context.TODO(), req.Slug); ok {
		errors.Init()
		errors.Add("slug", domain_err.MustBeUnique)
		sessions.Set(c, "errors", errors.ToString())

		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())

		c.Redirect(http.StatusFound, "/admins/categories")
		return
	}

	//------------------------
	//	upload and save image
	//------------------------
	imageFile, imageErr := c.FormFile("image")
	//require validation on image
	//if imageErr != nil {
	//	//validation on required tag
	//	errors.Init()
	//	errors.Add("image", domain_err.IsRequired)
	//	sessions.Set(c, "errors", errors.ToString())
	//
	//	old.Init()
	//	old.Set(c)
	//	sessions.Set(c, "olds", old.ToString())
	//
	//	c.Redirect(http.StatusFound, "/admins/categories")
	//
	//	return
	//}

	pathToUpload := ""
	if imageErr == nil {
		// file extension validation
		fileExtension := filepath.Ext(imageFile.Filename)
		ok := slices.Contains(util.AllowImageExtensions(), fileExtension)
		if !ok {
			errors.Init()
			errors.Add("image", domain_err.MustBeImage)
			sessions.Set(c, "errors", errors.ToString())

			old.Init()
			old.Set(c)
			sessions.Set(c, "olds", old.ToString())

			c.Redirect(http.StatusFound, "/admins/categories")
			return
		}

		//upload image and store on disk
		newImageName := util.GenerateFilename(imageFile.Filename)
		pathToUpload = viper.GetString("Upload.Categories") + newImageName
		uploadErr := c.SaveUploadedFile(imageFile, pathToUpload)
		if uploadErr != nil {
			fmt.Println("upload error:", uploadErr)
			errors.Init()
			errors.Add("image", domain_err.UploadImageError)
			sessions.Set(c, "errors", errors.ToString())

			old.Init()
			old.Set(c)
			sessions.Set(c, "olds", old.ToString())

			c.Redirect(http.StatusFound, "/admins/categories")

			return
		}
		req.Image = newImageName
	}

	//---------------------------
	//	end upload and save image
	//---------------------------

	newCategory, err := a.categorySrv.Create(c.Request.Context(), &req)
	if err != nil || newCategory.ID <= 0 {
		_ = os.Remove(pathToUpload)
		sessions.Set(c, "message", "خطا در ایجاد دسته بندی")
		c.Redirect(http.StatusFound, "/admins/categories")
		return
	}

	sessions.Set(c, "message", "ایجاد دسته بندی با موفقیت انجام شد")
	c.Redirect(http.StatusFound, "/admins/categories")
	return
}

// ShowCategory / EditCategory حذف شدند: نمایش و ویرایش دسته‌بندی حالا
// داخل مودال‌های همان صفحهٔ لیست (/admins/categories) انجام می‌شود.

func (a *AdminHandler) UpdateCategory(c *gin.Context) {

	catID, catIDErr := strconv.Atoi(c.Param("id"))
	if catIDErr != nil {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)

		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())

		c.Redirect(http.StatusFound, "/admins/categories/")
		return
	}

	// ویرایش از مودال همان صفحهٔ لیست انجام می‌شود؛ پس از هر خطا باید به لیست
	// برگردیم و مودال ویرایش همان دسته دوباره باز شود.
	url := "/admins/categories"
	keepModalOpen := func() {
		sessions.Set(c, "modal_kind", "edit")
		sessions.Set(c, "modal_id", strconv.Itoa(catID))
	}

	var req requests.UpdateCategoryRequest
	_ = c.Request.ParseForm()
	if err := c.ShouldBind(&req); err != nil {
		errors.Init()
		errors.SetFromErrors(err)

		sessions.Set(c, "errors", errors.ToString())

		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())
		keepModalOpen()

		c.Redirect(http.StatusFound, url)
		return
	}

	categoryData, catErr := a.categorySrv.Show(c, catID)
	if catErr.Code == 404 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, url)
		return
	}
	if catErr.Code == 500 {
		sessions.Set(c, "message", domain_err.InternalServerError)
		c.Redirect(http.StatusFound, "/admins/categories/")
		return
	}

	//slug unique validation
	if categoryData.Slug != req.Slug {
		if ok := a.categorySrv.CheckSlugUniqueness(context.TODO(), req.Slug); ok {
			errors.Init()
			errors.Add("slug", domain_err.MustBeUnique)
			sessions.Set(c, "errors", errors.ToString())

			old.Init()
			old.Set(c)
			sessions.Set(c, "olds", old.ToString())
			keepModalOpen()

			c.Redirect(http.StatusFound, url)
			return
		}
	}

	//------------------------
	//	upload and save image
	//------------------------
	imageFile, imageErr := c.FormFile("image")

	pathToUpload := ""
	if imageErr != nil {
		req.Image = categoryData.Image
	}
	if imageErr == nil {
		// file extension validation
		fileExtension := filepath.Ext(imageFile.Filename)
		ok := slices.Contains(util.AllowImageExtensions(), fileExtension)
		if !ok {
			errors.Init()
			errors.Add("image", domain_err.MustBeImage)
			sessions.Set(c, "errors", errors.ToString())

			old.Init()
			old.Set(c)
			sessions.Set(c, "olds", old.ToString())
			keepModalOpen()

			c.Redirect(http.StatusFound, url)
			return
		}

		//upload image and store on disk
		newImageName := util.GenerateFilename(imageFile.Filename)
		pathToUpload = viper.GetString("Upload.Categories") + newImageName
		uploadErr := c.SaveUploadedFile(imageFile, pathToUpload)
		if uploadErr != nil {
			fmt.Println("upload error:", uploadErr)
			errors.Init()
			errors.Add("image", domain_err.UploadImageError)
			sessions.Set(c, "errors", errors.ToString())

			old.Init()
			old.Set(c)
			sessions.Set(c, "olds", old.ToString())
			keepModalOpen()

			c.Redirect(http.StatusFound, url)

			return
		}
		req.Image = newImageName
	}

	//---------------------------
	//	end upload and save image
	//---------------------------

	categoryUpdateErr := a.categorySrv.Edit(c, catID, &req)

	if categoryUpdateErr.Code > 0 {
		if categoryUpdateErr.Code == 404 {
			sessions.Set(c, "message", domain_err.RecordNotFound)
			c.Redirect(http.StatusFound, "/admins/categories/")
			return
		}
		if categoryUpdateErr.Code == 500 {
			sessions.Set(c, "message", domain_err.InternalServerError)
			c.Redirect(http.StatusFound, "/admins/categories/")
			return
		}
	}

	if pathToUpload != "" {
		_ = os.Remove(viper.GetString("upload.categories") + categoryData.Image)
	}
	sessions.Set(c, "message", custom_messages.CategoryUpdatedSucc)
	c.Redirect(http.StatusFound, "/admins/categories/")
	return

}

// CategoryProducts sends the admin to the product list pre-filtered by the
// category (the list page owns the filtering).
func (a *AdminHandler) CategoryProducts(c *gin.Context) {
	c.Redirect(http.StatusFound, fmt.Sprintf("/admins/products?category_id=%s", c.Param("id")))
	return
}

// BrandProducts is the brand counterpart of CategoryProducts.
func (a *AdminHandler) BrandProducts(c *gin.Context) {
	c.Redirect(http.StatusFound, fmt.Sprintf("/admins/products?brand_id=%s", c.Param("id")))
	return
}
