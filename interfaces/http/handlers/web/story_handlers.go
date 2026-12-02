package handlers

import (
	"net/http"
	"time"

	responses "shop/application/dto/admin"
	"shop/interfaces/http/response"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
)

// ShowStory renders the standalone «استوری» viewer: the Aparat/YouTube video
// plus the linked product card (image, title, price and a «مشاهده محصول»
// button). It is reached from the admin «پیش‌نمایش» link and directly at
// /story/:id. The home story strip itself links straight to the product page
// (the frozen home-template contract), so this page is the video experience.
func (p PublicHandler) ShowStory(c *gin.Context) {
	id := util.StringToUint(c.Param("id"))
	if id == 0 || p.storySrv == nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	story, err := p.storySrv.Show(c, id)
	if err != nil || story == nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	view := responses.ToStory(story, story.IsActiveAt(time.Now()))

	response.CustomerRender(c, http.StatusOK, "story", gin.H{
		"TITLE":      "استوری — " + view.Title,
		"STORY":      view,
		"MEDIA_PATH": util.GetProductStoragePath(),
	})
}
