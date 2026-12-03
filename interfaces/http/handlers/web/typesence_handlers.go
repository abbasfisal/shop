package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	responses "shop/application/dto/admin"
	"shop/interfaces/http/response"
	"shop/pkg/util"

	"github.com/gin-gonic/gin"
	"github.com/typesense/typesense-go/v3/typesense/api"
	"github.com/typesense/typesense-go/v3/typesense/api/pointer"
)

// SearchProductByTypesence realtime product search.
// Response shape is fixed by tsearch.html: {results:[{title, link}]}.
//
// Typesense is optional: when the client is missing, the collection is not
// ready, or the query fails, we transparently fall back to the database search
// so the search box never returns a 500.
func (p PublicHandler) SearchProductByTypesence(c *gin.Context) {
	query := strings.TrimSpace(c.DefaultQuery("q", ""))
	if query == "" {
		c.JSON(http.StatusOK, gin.H{"results": []string{}})
		return
	}

	results := []map[string]interface{}{}

	if p.dep.TypeSenceClient != nil {
		searchParams := &api.SearchCollectionParams{
			Q:       pointer.String(query),
			QueryBy: pointer.String("title,sku,description,category,brand"),
		}
		searchResults, err := p.dep.TypeSenceClient.
			Collection("products").Documents().
			Search(c.Request.Context(), searchParams)

		if err != nil && strings.Contains(err.Error(), "Could not infer field") {
			// older collection schema without the rich fields — retry on the
			// legacy field set so search keeps working until search:reindex --recreate
			searchParams.QueryBy = pointer.String("title,sku")
			searchResults, err = p.dep.TypeSenceClient.
				Collection("products").Documents().
				Search(c.Request.Context(), searchParams)
		}

		if err == nil && searchResults != nil && searchResults.Hits != nil {
			for _, hit := range *searchResults.Hits {
				if hit.Document == nil {
					continue
				}
				document := *hit.Document

				title, _ := document["title"].(string)
				sku, _ := document["sku"].(string)
				slug, _ := document["slug"].(string)

				rawImg, _ := document["image"].(string)
				imageURL := ""
				if rawImg != "" {
					if strings.HasPrefix(rawImg, "http") || strings.HasPrefix(rawImg, "/") {
						imageURL = rawImg
					} else {
						imageURL = util.GetProductStoragePath() + rawImg
					}
				}
				price, orig, disc := 0, 0, 0
				if v, ok := document["sale_price"].(float64); ok {
					price = int(v)
				}
				if v, ok := document["original_price"].(float64); ok {
					orig = int(v)
				}
				if v, ok := document["discount"].(float64); ok {
					disc = int(v)
				}

				link := fmt.Sprintf("http://%s:%s/product/%s/%s",
					os.Getenv("APP_HOST"),
					os.Getenv("APP_PORT"),
					sku,
					slug,
				)

				results = append(results, map[string]interface{}{
					"title":          title,
					"link":           link,
					"image":          imageURL,
					"price":          price,
					"original_price": orig,
					"discount":       disc,
				})
			}
		}
	}

	// Fallback to the database search when Typesense is unavailable, errored,
	// or returned nothing — keeps the live search box working in every env.
	if len(results) == 0 {
		if pg, dbErr := p.homeSrv.SearchProducts(c, query); dbErr == nil {
			if prods, ok := pg.Rows.(*responses.Products); ok {
				for _, it := range prods.Data {
					img := ""
					if it.Images != nil && len(it.Images.Data) > 0 {
						img = util.GetProductStoragePath() + it.Images.Data[0].OriginalPath
					}
					link := fmt.Sprintf("http://%s:%s/product/%s/%s",
						os.Getenv("APP_HOST"),
						os.Getenv("APP_PORT"),
						it.Sku,
						it.Slug,
					)
					results = append(results, map[string]interface{}{
						"title":          it.Title,
						"link":           link,
						"image":          img,
						"price":          int(it.EffectivePrice),
						"original_price": int(it.OriginalPrice),
						"discount":       int(it.Discount),
					})
				}
			}
		}
	}

	// record the live-search term for the admin «کلمات جستجوی کاربران» report
	p.recordSearch(c, query, "typesense", len(results))

	c.JSON(http.StatusOK, gin.H{"results": results})
}

func (p PublicHandler) ShowTypeSenceForm(c *gin.Context) {
	response.CustomerRender(c, http.StatusFound, "tsearch",
		gin.H{
			"title": "search",
		})
	return
}
