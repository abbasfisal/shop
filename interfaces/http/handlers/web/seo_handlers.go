package handlers

import (
	"encoding/xml"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Robots serves /robots.txt.
func (p PublicHandler) Robots(c *gin.Context) {
	scheme := "https"
	if c.Request.TLS == nil {
		scheme = "http"
	}
	base := scheme + "://" + c.Request.Host
	body := "User-agent: *\n" +
		"Allow: /\n" +
		"Disallow: /admins\n" +
		"Disallow: /checkout\n" +
		"Disallow: /cart\n" +
		"Disallow: /profile\n" +
		"Disallow: /orders\n" +
		"Disallow: /login\n" +
		"Disallow: /wishlist\n" +
		"Sitemap: " + base + "/sitemap.xml\n"
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(body))
}

// Sitemap serves /sitemap.xml built from products + categories.
func (p PublicHandler) Sitemap(c *gin.Context) {
	scheme := "https"
	if c.Request.TLS == nil {
		scheme = "http"
	}
	base := scheme + "://" + c.Request.Host

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")

	loc := func(u string) string {
		var buf strings.Builder
		_ = xml.EscapeText(&buf, []byte(u))
		return buf.String()
	}

	// home
	b.WriteString("  <url><loc>" + loc(base+"/") + "</loc></url>\n")

	// products
	if products, err := p.homeSrv.GetProducts(c.Request.Context(), 5000); err.Code == 0 && products != nil {
		for _, pr := range products.Data {
			if pr.Slug == "" || pr.Sku == "" {
				continue
			}
			u := base + "/product/" + pr.Sku + "/" + pr.Slug
			b.WriteString("  <url><loc>" + loc(u) + "</loc></url>\n")
		}
	}

	// categories
	if cats, err := p.homeSrv.GetCategories(c.Request.Context(), 1000); err.Code == 0 && cats != nil {
		for _, cat := range cats.Data {
			if cat.Slug == "" {
				continue
			}
			u := base + "/search/" + cat.Slug
			b.WriteString("  <url><loc>" + loc(u) + "</loc></url>\n")
		}
	}

	b.WriteString("</urlset>\n")
	c.Data(http.StatusOK, "application/xml; charset=utf-8", []byte(b.String()))
}