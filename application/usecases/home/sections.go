package home

import (
	"context"
	"encoding/json"
	"strings"
)

// Homepage middle-section keys. Only these data-driven blocks are reorderable
// via the admin drag & drop; the header, hero slider and footer stay fixed.
const (
	SectionAmazing             = "amazing"
	SectionBannersTwo          = "banners2"
	SectionCategories          = "categories"
	SectionBannersFour         = "banners4"
	SectionBestSelling         = "bestselling"
	SectionBrands              = "brands"
	SectionDiscounted          = "discounted"
	SectionSlidersMid          = "sliders_mid"
	SectionLatest              = "latest"
	SectionSlidersBeforeFooter = "sliders_before_footer"
)

// SettingHomeSectionOrder is the settings key holding the JSON array order.
const SettingHomeSectionOrder = "home_section_order"

// DefaultHomeSectionOrder is the order used when nothing is configured — it
// mirrors the original hardcoded home.html layout.
var DefaultHomeSectionOrder = []string{
	SectionAmazing,
	SectionBannersTwo,
	SectionCategories,
	SectionBannersFour,
	SectionBestSelling,
	SectionBrands,
	SectionDiscounted,
	SectionSlidersMid,
	SectionLatest,
	SectionSlidersBeforeFooter,
}

var knownSection = map[string]bool{
	SectionAmazing:             true,
	SectionBannersTwo:          true,
	SectionCategories:          true,
	SectionBannersFour:         true,
	SectionBestSelling:         true,
	SectionBrands:              true,
	SectionDiscounted:          true,
	SectionSlidersMid:          true,
	SectionLatest:              true,
	SectionSlidersBeforeFooter: true,
}

// IsReorderableSection reports whether key is one of the draggable middle blocks.
func IsReorderableSection(key string) bool {
	return knownSection[key]
}

// NormalizeHomeSectionOrder validates keys, drops unknowns, de-duplicates, and
// appends any missing known section in default order so a newly added section
// never silently disappears from the storefront.
func NormalizeHomeSectionOrder(keys []string) []string {
	seen := make(map[string]bool, len(DefaultHomeSectionOrder))
	out := make([]string, 0, len(DefaultHomeSectionOrder))
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" || !knownSection[k] || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	for _, k := range DefaultHomeSectionOrder {
		if !seen[k] {
			out = append(out, k)
		}
	}
	return out
}

// sectionOrder reads the configured order (JSON array) from settings and falls
// back to the default on any error / empty value.
func (h *HomeService) sectionOrder(ctx context.Context) []string {
	if h.settingSrv == nil {
		return DefaultHomeSectionOrder
	}
	raw, err := h.settingSrv.Get(ctx, SettingHomeSectionOrder)
	if err != nil || strings.TrimSpace(raw) == "" {
		return DefaultHomeSectionOrder
	}
	var keys []string
	if json.Unmarshal([]byte(raw), &keys) != nil {
		return DefaultHomeSectionOrder
	}
	return NormalizeHomeSectionOrder(keys)
}
