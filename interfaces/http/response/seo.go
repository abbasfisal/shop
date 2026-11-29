package response

import (
	"encoding/json"
	"html/template"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// SEO holds the per-page search-engine metadata injected into every response.
type SEO struct {
	Title       string
	Description string
	Canonical   string
	OGType      string
	OGImage     string
	JSONLD      template.HTML
	Robots      string
}

// buildSEO assembles default SEO tags from the request + view-model. Pages can
// add their own structured data through the PRODUCT_JSONLD key.
func buildSEO(c *gin.Context, data gin.H) SEO {
	appName := viper.GetString("APP.Name")
	if appName == "" {
		appName = "فروشگاه"
	}

	title, _ := data["TITLE"].(string)
	if title == "" {
		title = appName
	}

	scheme := "https"
	if c.Request.TLS == nil {
		scheme = "http"
	}
	base := scheme + "://" + c.Request.Host
	canonical := base + c.Request.URL.Path
	if c.Request.URL.RawQuery != "" {
		// strip tracking/filters from canonical
		q := c.Request.URL.Query()
		q.Del("utm_source")
		q.Del("utm_medium")
		q.Del("utm_campaign")
		if enc := q.Encode(); enc != "" {
			canonical += "?" + enc
		}
	}

	description := "بهترین محصولات را با قیمت مناسب و ارسال سریع خریداری کنید."
	ogImage := base + "/assets/shop/img/seller-logo.png"

	// default graph: Organization + WebSite (with search action)
	graph := map[string]interface{}{
		"@context": "https://schema.org",
		"@graph": []interface{}{
			map[string]interface{}{
				"@type": "Organization",
				"name":  appName,
				"url":   base,
			},
			map[string]interface{}{
				"@type": "WebSite",
				"name":  appName,
				"url":   base,
				"potentialAction": map[string]interface{}{
					"@type":       "SearchAction",
					"target":      base + "/search?q={search_term_string}",
					"query-input": "required name=search_term_string",
				},
			},
		},
	}
	// page-specific product structured data (set by the single-product handler)
	if raw, ok := data["PRODUCT_JSONLD"].(string); ok && raw != "" {
		var product map[string]interface{}
		if json.Unmarshal([]byte(raw), &product) == nil {
			graph["@graph"] = append(graph["@graph"].([]interface{}), product)
		}
	}

	rawJSON, _ := json.Marshal(graph)
	script := template.HTML(`<script type="application/ld+json">` + string(rawJSON) + `</script>`)

	return SEO{
		Title:       title,
		Description: description,
		Canonical:   canonical,
		OGType:      "website",
		OGImage:     ogImage,
		JSONLD:      script,
		Robots:      "index,follow",
	}
}

// escapeJSON is a tiny helper kept for callers that build JSON strings.
func escapeJSON(s string) string {
	b, _ := json.Marshal(s)
	return strings.Trim(string(b), `"`)
}