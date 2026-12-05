package responses

import (
	"net/url"
	"strings"

	"shop/domain/entities"
	"shop/pkg/util"
)

// Story is the admin/storefront view of one «استوری» row.
type Story struct {
	ID             uint
	Title          string // effective title (override or first product title)
	CustomTitle    string
	VideoURL       string
	EmbedKind      string // "aparat" | "youtube" | "file" | "link"
	EmbedURL       string
	Image          string        // cover image (first product)
	Products       []HomeProduct // draggable rail (linked products)
	ProductCount   int
	Status         bool
	StatusText     string
	StartsAt       string
	EndsAt         string
	Schedule       string
	SortOrder      int
	CurrentlyShown bool
	CreatedAt      string
}

type Stories struct {
	Data []Story
}

func ToStory(s *entities.Story, nowIsActive bool) *Story {
	if s == nil {
		return nil
	}

	statusText := "غیرفعال"
	if s.Status {
		statusText = "فعال"
	}

	startsAt, endsAt := "", ""
	if s.StartsAt != nil {
		startsAt = s.StartsAt.Format("2006-01-02")
	}
	if s.EndsAt != nil {
		endsAt = s.EndsAt.Format("2006-01-02")
	}
	schedule := "بدون محدودیت"
	switch {
	case s.StartsAt != nil && s.EndsAt != nil:
		schedule = util.FormatJalali(*s.StartsAt) + " تا " + util.FormatJalali(*s.EndsAt)
	case s.StartsAt != nil:
		schedule = "از " + util.FormatJalali(*s.StartsAt)
	case s.EndsAt != nil:
		schedule = "تا " + util.FormatJalali(*s.EndsAt)
	}

	products := make([]HomeProduct, 0, len(s.Products))
	for _, sp := range s.Products {
		if sp == nil || sp.Product.ID == 0 {
			continue
		}
		products = append(products, ToHomeProduct(&sp.Product))
	}

	embedKind, embedURL := EmbedInfo(s.VideoURL)

	image := ""
	if len(products) > 0 {
		image = products[0].Image
	}

	return &Story{
		ID:             s.ID,
		Title:          s.EffectiveTitle(),
		CustomTitle:    s.Title,
		VideoURL:       s.VideoURL,
		EmbedKind:      embedKind,
		EmbedURL:       embedURL,
		Image:          image,
		Products:       products,
		ProductCount:   len(products),
		Status:         s.Status,
		StatusText:     statusText,
		StartsAt:       startsAt,
		EndsAt:         endsAt,
		Schedule:       schedule,
		SortOrder:      s.SortOrder,
		CurrentlyShown: nowIsActive,
		CreatedAt:      s.CreatedAt.Format("2006-01-02 15:04"),
	}
}

// ToStories projects a slice (the "shown now" flag is not used by the admin list).
func ToStories(stories []*entities.Story) *Stories {
	out := &Stories{Data: make([]Story, 0, len(stories))}
	for _, s := range stories {
		out.Data = append(out.Data, *ToStory(s, false))
	}
	return out
}

// EmbedInfo turns a video URL into an embeddable form.
//
//	aparat  → https://www.aparat.com/video/video/embed/videohash/<hash>/vt/frame
//	youtube → https://www.youtube.com/embed/<id>
//	file    → the URL itself (mp4/webm/ogg/m3u8, played with <video>)
//	link    → "" (the template falls back to a plain link; used for Aparat
//	          «shorts» links, which Aparat does not expose an embed for)
func EmbedInfo(videoURL string) (kind, embed string) {
	raw := strings.TrimSpace(videoURL)
	if raw == "" {
		return "", ""
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Host == "" {
		return "", ""
	}

	host := strings.ToLower(u.Hostname())
	path := strings.Trim(u.Path, "/")
	segments := strings.Split(path, "/")

	switch {
	case strings.Contains(host, "aparat.com"):
		// shorts links cannot be embedded (no videohash exposed) → fallback link
		if len(segments) > 0 && segments[0] == "shorts" {
			return "link", raw
		}
		hash := ""
		for i, seg := range segments {
			if seg == "videohash" && i+1 < len(segments) {
				hash = segments[i+1]
				break
			}
		}
		if hash == "" && len(segments) > 0 {
			// /v/<hash> or /<hash>
			hash = segments[len(segments)-1]
		}
		if hash == "" {
			return "", ""
		}
		return "aparat", "https://www.aparat.com/video/video/embed/videohash/" + hash + "/vt/frame"

	case host == "youtu.be" || strings.Contains(host, "youtube.com"):
		id := ""
		if host == "youtu.be" {
			id = segments[0]
		} else if v := u.Query().Get("v"); v != "" {
			id = v
		} else if len(segments) >= 2 && (segments[0] == "embed" || segments[0] == "shorts") {
			id = segments[1]
		}
		if id == "" {
			return "", ""
		}
		return "youtube", "https://www.youtube.com/embed/" + id

	default:
		lower := strings.ToLower(path)
		for _, ext := range []string{".mp4", ".webm", ".ogg", ".m3u8"} {
			if strings.HasSuffix(lower, ext) {
				return "file", raw
			}
		}
		return "link", raw
	}
}
