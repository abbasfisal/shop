package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	responses "shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/domain/entities"
	"shop/infrastructure/messages"
	"shop/interfaces/http/requests/admin"
	"shop/interfaces/http/response"
	"shop/pkg/errors"
	"shop/pkg/old"
	"shop/pkg/sessions"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
)

// storyFormData binds + validates the story form (create and edit).
// It returns false when the request must stop (errors are flashed).
func (a *AdminHandler) storyFormData(c *gin.Context) (requests.CreateStoryRequest, bool) {
	_ = c.Request.ParseForm()

	var req requests.CreateStoryRequest
	if err := c.ShouldBind(&req); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", errors.ToString())
		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())
		return req, false
	}

	if formErrs := requests.ValidateStoryForm(c.Request.PostForm); len(formErrs) > 0 {
		errors.Init()
		for key, msg := range formErrs {
			errors.Add(key, msg)
		}
		sessions.Set(c, "errors", errors.ToString())
		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())
		return req, false
	}

	req.Title = strings.TrimSpace(req.Title)
	req.VideoURL = strings.TrimSpace(req.VideoURL)
	// products[] is a repeated form key — read it directly (like the slider form)
	req.ProductIDs = c.Request.PostForm["products[]"]
	return req, true
}

// storySelectedJSON is the hidden JSON the form's product picker preloads.
func storySelectedJSON(story *entities.Story) string {
	if story == nil || len(story.Products) == 0 {
		return "[]"
	}
	payload := make([]map[string]interface{}, 0, len(story.Products))
	for _, sp := range story.Products {
		if sp == nil || sp.Product.ID == 0 {
			continue
		}
		view := responses.ToHomeProduct(&sp.Product)
		payload = append(payload, map[string]interface{}{
			"product_id": sp.Product.ID,
			"title":      sp.Product.Title,
			"sku":        sp.Product.Sku,
			"image":      view.Image,
			"price":      view.Price,
			"in_stock":   view.InStock,
		})
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func (a *AdminHandler) IndexStory(c *gin.Context) {
	pg := adminPage(c, "page", 10)
	page, err := a.storySrv.AdminIndex(c, c.Query("q"), c.Query("status"), pg)
	if err != nil {
		response.Error500(c)
		return
	}

	response.Render(c, http.StatusOK, "admin_index_story", gin.H{
		"TITLE":           "استوری‌های فروشگاه",
		"STORY_PAGE":      page,
		"Q":               c.Query("q"),
		"STATUS":          c.Query("status"),
		"MEDIA_PATH":      util.GetProductStoragePath(),
		"STORIES_ENABLED": a.settingSrv.StoriesEnabled(c),
	})
	return
}

func (a *AdminHandler) CreateStory(c *gin.Context) {
	response.Render(c, http.StatusOK, "admin_create_story", gin.H{
		"TITLE":         "استوری جدید",
		"STORY":         responses.Story{Status: true, SortOrder: 0},
		"SELECTED_JSON": "[]",
		"MEDIA_PATH":    util.GetProductStoragePath(),
		"STATUS":        "1",
	})
	return
}

func (a *AdminHandler) StoreStory(c *gin.Context) {
	req, ok := a.storyFormData(c)
	if !ok {
		c.Redirect(http.StatusFound, "/admins/stories/create")
		return
	}

	story, err := a.storySrv.Store(c, req.ToStory(), req.ProductIDList())
	if err != nil || story == nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/stories/create")
		return
	}

	sessions.Set(c, "message", "استوری با موفقیت ایجاد شد")
	c.Redirect(http.StatusFound, "/admins/stories")
	return
}

func (a *AdminHandler) EditStory(c *gin.Context) {
	storyID := util.StringToUint(c.Param("id"))
	story, err := a.storySrv.Show(c, storyID)
	if err != nil {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, "/admins/stories")
		return
	}

	response.Render(c, http.StatusOK, "admin_create_story", gin.H{
		"TITLE":         "ویرایش استوری",
		"STORY":         responses.ToStory(story, false),
		"SELECTED_JSON": storySelectedJSON(story),
		"MEDIA_PATH":    util.GetProductStoragePath(),
		"IS_EDIT":       true,
	})
	return
}

func (a *AdminHandler) UpdateStory(c *gin.Context) {
	storyID := util.StringToUint(c.Param("id"))
	if storyID == 0 {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/stories")
		return
	}

	req, ok := a.storyFormData(c)
	if !ok {
		c.Redirect(http.StatusFound, "/admins/stories/"+c.Param("id")+"/edit")
		return
	}

	if err := a.storySrv.Update(c, storyID, req.ToStory(), req.ProductIDList()); err != nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/stories/"+c.Param("id")+"/edit")
		return
	}

	sessions.Set(c, "message", domain_err.SuccessfullyUpdated)
	c.Redirect(http.StatusFound, "/admins/stories")
	return
}

func (a *AdminHandler) DeleteStory(c *gin.Context) {
	storyID := util.StringToUint(c.Param("id"))
	if storyID == 0 {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/stories")
		return
	}

	if err := a.storySrv.Delete(c, storyID); err != nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
	} else {
		sessions.Set(c, "message", custom_messages.DeleteSuccessfully)
	}
	c.Redirect(http.StatusFound, "/admins/stories")
	return
}

// ToggleStoryStatus flips a story between فعال / غیرفعال
// (POST /admins/stories/:id/status with optional form field `status`).
func (a *AdminHandler) ToggleStoryStatus(c *gin.Context) {
	storyID := util.StringToUint(c.Param("id"))
	if storyID == 0 {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/stories")
		return
	}

	status := strings.TrimSpace(c.PostForm("status"))
	if status != "0" && status != "1" {
		// toggle based on the current value when nothing valid was posted
		story, err := a.storySrv.Show(c, storyID)
		if err != nil {
			sessions.Set(c, "message", domain_err.RecordNotFound)
			c.Redirect(http.StatusFound, "/admins/stories")
			return
		}
		status = "0"
		if story.Status {
			status = "0"
		} else {
			status = "1"
		}
	}

	if err := a.storySrv.SetStatus(c, storyID, status == "1"); err != nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/stories")
		return
	}

	sessions.Set(c, "message", custom_messages.ProductUpdatedSuccessfully)
	c.Redirect(http.StatusFound, refererOr(c, "/admins/stories"))
}

// ToggleStoriesEnabled flips the global «نمایش استوری‌ها» switch
// (POST /admins/stories/settings with form field `enabled` = "0"/"1").
func (a *AdminHandler) ToggleStoriesEnabled(c *gin.Context) {
	_ = c.Request.ParseForm()
	enabled := strings.TrimSpace(c.PostForm("enabled")) != "0"

	if err := a.settingSrv.SetStoriesEnabled(c, enabled); err != nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/stories")
		return
	}

	if enabled {
		sessions.Set(c, "message", "نمایش استوری‌ها در سایت فعال شد")
	} else {
		sessions.Set(c, "message", "نمایش استوری‌ها در سایت غیرفعال شد")
	}
	c.Redirect(http.StatusFound, "/admins/stories")
}
