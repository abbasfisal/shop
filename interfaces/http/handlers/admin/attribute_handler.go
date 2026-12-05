package handlers

import (
	"fmt"
	"net/http"
	"shop/application/dto/admin"
	"shop/domain/domain_err"
	"shop/infrastructure/messages"
	"shop/interfaces/http/requests/admin"
	"shop/interfaces/http/response"
	"shop/pkg/errors"
	"shop/pkg/old"
	"shop/pkg/pagination"
	"shop/pkg/sessions"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func (a *AdminHandler) CreateAttribute(c *gin.Context) {
	c.Redirect(http.StatusFound, "/admins/attributes")
	return
}

func (a *AdminHandler) StoreAttribute(c *gin.Context) {
	//todo: check uniqueness of title in given category

	var req requests.CreateAttributeRequest

	_ = c.Request.ParseForm()
	err := c.ShouldBind(&req)
	if err != nil {
		fmt.Println("err:", err)
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", errors.ToString())

		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())

		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}

	newAttr, Aerr := a.attributeSrv.Create(c, &req)

	if Aerr != nil || newAttr.ID <= 0 {
		fmt.Println("Error in creating new attribute : ", err)
		sessions.Set(c, "message", custom_messages.AttributeCreateFailed)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}

	sessions.Set(c, "message", custom_messages.AttributeCreateSuccessful)
	c.Redirect(http.StatusFound, "/admins/attributes")
	return
}

func (a *AdminHandler) IndexAttribute(c *gin.Context) {

	tab := c.DefaultQuery("tab", "attributes")

	// Full (unpaginated) attribute list — feeds the create/edit modals' selects.
	attributes, attrErr := a.attributeSrv.Index(c)
	if attrErr.Code == 500 {
		response.Error500(c)
		return
	}
	if attributes == nil {
		attributes = &responses.Attributes{}
	}

	// Attributes tab: search (q) + status filter + pagination (page).
	attrPage, aErr := a.attributeSrv.AdminIndex(c, c.Query("q"), c.Query("status"), adminPage(c, "page", 10))
	if aErr != nil {
		response.Error500(c)
		return
	}

	// Values tab: search (vq) + status filter (vstatus) + attribute filter
	// (vattr) + its own pagination (vpage).
	valPage, vErr := a.attrValueSrv.AdminIndex(c, c.Query("vq"), c.Query("vstatus"), adminUint(c, "vattr"), adminPage(c, "vpage", 10))
	if vErr != nil {
		response.Error500(c)
		return
	}

	response.Render(c, 200, "admin_index_attribute",
		gin.H{
			"TITLE":      "لیست اتریبیوت ها",
			"ATTRIBUTES": attributes,
			"ATTR_PAGE":  attrPage,
			"VAL_PAGE":   valPage,
			"TAB":        tab,
			"Q":          c.Query("q"),
			"STATUS":     c.Query("status"),
			"VQ":         c.Query("vq"),
			"VSTATUS":    c.Query("vstatus"),
			"VATTR":      c.Query("vattr"),
		})
	return

}

// ToggleAttributeActive flips an attribute's active flag (?active=true|false).
func (a *AdminHandler) ToggleAttributeActive(c *gin.Context) {
	attributeID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}
	active := c.Query("active") != "false"
	if tErr := a.attributeSrv.SetActive(c, attributeID, active); tErr != nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}
	sessions.Set(c, "message", custom_messages.AttributeUpdatedSuccessfully)
	c.Redirect(http.StatusFound, refererOr(c, "/admins/attributes"))
}

// DeleteAttribute soft-deletes an attribute.
func (a *AdminHandler) DeleteAttribute(c *gin.Context) {
	attributeID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}
	if dErr := a.attributeSrv.Delete(c, attributeID); dErr != nil {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}
	sessions.Set(c, "message", custom_messages.DeleteSuccessfully)
	c.Redirect(http.StatusFound, refererOr(c, "/admins/attributes"))
}

// adminPage parses a positive page number from the query (defaults to 1).
func adminPage(c *gin.Context, key string, limit int) *pagination.Pagination {
	page, err := strconv.Atoi(c.Query(key))
	if err != nil || page < 1 {
		page = 1
	}
	return &pagination.Pagination{Limit: limit, Page: page}
}

// adminUint parses an unsigned id from the query (0 when missing/invalid).
func adminUint(c *gin.Context, key string) uint {
	n, err := strconv.ParseUint(c.Query(key), 10, 64)
	if err != nil {
		return 0
	}
	return uint(n)
}

// refererOr returns the referer header, or fallback when empty.
func refererOr(c *gin.Context, fallback string) string {
	if r := c.Request.Referer(); r != "" {
		return r
	}
	return fallback
}

func (a *AdminHandler) ShowAttribute(c *gin.Context) {
	c.Redirect(http.StatusFound, "/admins/attributes")
}

func (a *AdminHandler) UpdateAttribute(c *gin.Context) {

	attributeID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}

	url := fmt.Sprintf("/admins/attributes?editattr=%d", attributeID)

	oldAttribute, oldErr := a.attributeSrv.Show(c, attributeID)

	if oldErr.Code == 404 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}
	if oldErr.Code == 500 {
		sessions.Set(c, "message", domain_err.InternalServerError)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}

	var req requests.CreateAttributeRequest

	_ = c.Request.ParseForm()
	bErr := c.ShouldBind(&req)
	if bErr != nil {
		errors.Init()
		errors.SetFromErrors(bErr)
		sessions.Set(c, "errors", errors.ToString())

		old.Init()
		old.Set(c)
		sessions.Set(c, "olds", old.ToString())

		c.Redirect(http.StatusFound, url)
		return
	}

	//don't need to update
	codeChanged := req.NormalizedCode() != "" && req.NormalizedCode() != oldAttribute.Code
	if oldAttribute.Title == strings.TrimSpace(req.Title) &&
		oldAttribute.InputType == req.NormalizedInputType() &&
		!codeChanged {
		sessions.Set(c, "message", custom_messages.AttributeUpdatedSuccessfully)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}

	updateErr := a.attributeSrv.Update(c, attributeID, &req)
	if updateErr.Code == 404 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}
	if updateErr.Code == 500 {
		sessions.Set(c, "message", domain_err.InternalServerError)
		c.Redirect(http.StatusFound, "/admins/attributes")
		return
	}

	sessions.Set(c, "message", custom_messages.AttributeUpdatedSuccessfully)
	c.Redirect(http.StatusFound, "/admins/attributes")
}

func (a *AdminHandler) AppendAttribute(c *gin.Context) {

	//convert string id to int
	inventoryID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, "/admins/products")
		return
	}
	attributes := c.PostFormArray("attributes")
	if len(attributes) <= 0 {
		c.Redirect(http.StatusFound, c.Request.Referer())
		return
	}

	//store attributes
	pAttrErr := a.productSrv.AppendAttributesToInventory(c, inventoryID, attributes)
	if pAttrErr.Code == 404 {
		sessions.Set(c, "message", domain_err.RecordNotFound)
		c.Redirect(http.StatusFound, c.Request.Referer())
		return
	}
	if pAttrErr.Code == 500 {
		sessions.Set(c, "message", domain_err.InternalServerError)
		c.Redirect(http.StatusFound, c.Request.Referer())
		return
	}

	sessions.Set(c, "message", domain_err.SuccessfullyCreated)

	c.Redirect(http.StatusFound, c.Request.Referer())
	return
}

// DeleteProductAttribute removes one product↔attribute-value row of the
// legacy add-attributes page (link: /admins/products-attributes/:id/delete).
func (a *AdminHandler) DeleteProductAttribute(c *gin.Context) {
	productAttributeID, convErr := strconv.Atoi(c.Param("id"))
	back := c.Request.Referer()
	if back == "" {
		back = "/admins/products"
	}
	if convErr != nil {
		sessions.Set(c, "message", domain_err.IDIsNotCorrect)
		c.Redirect(http.StatusFound, back)
		return
	}

	dErr := a.productSrv.DeleteProductAttribute(c, productAttributeID)
	if dErr.Code > 0 {
		sessions.Set(c, "message", domain_err.SomethingWrongHappened)
		c.Redirect(http.StatusFound, back)
		return
	}

	sessions.Set(c, "message", custom_messages.DeleteSuccessfully)
	c.Redirect(http.StatusFound, back)
	return
}

func (a *AdminHandler) GetAttributesByCategoryID(c *gin.Context) {
	// legacy AJAX route used by the attribute-value pages to fill the picker.
	// Attributes are not category scoped anymore → return every attribute
	// (with its values) in the shape those pages expect: {Data:[{ID,Title}]}.
	attributes, aErr := a.attributeSrv.Index(c)
	if aErr.Code > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attributes"})
		return
	}
	c.JSON(http.StatusOK, attributes)
}

// GetAttributesJSON feeds the product create/edit combination builder:
// GET /admins/api/attributes → {data:[{id,title,code,values:[{id,value}]}]}
func (a *AdminHandler) GetAttributesJSON(c *gin.Context) {
	attributes, aErr := a.attributeSrv.Index(c)
	if aErr.Code > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": domain_err.SomethingWrongHappened})
		return
	}

	type valueJSON struct {
		ID    uint   `json:"id"`
		Value string `json:"value"`
	}
	type attributeJSON struct {
		ID     uint        `json:"id"`
		Title  string      `json:"title"`
		Code   string      `json:"code"`
		Values []valueJSON `json:"values"`
	}

	data := make([]attributeJSON, 0, len(attributes.Data))
	for _, attr := range attributes.Data {
		row := attributeJSON{ID: attr.ID, Title: attr.Title, Code: attr.Code, Values: []valueJSON{}}
		if attr.AttributeValues != nil {
			for _, v := range attr.AttributeValues.Data {
				row.Values = append(row.Values, valueJSON{ID: v.ID, Value: v.Title})
			}
		}
		data = append(data, row)
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}
