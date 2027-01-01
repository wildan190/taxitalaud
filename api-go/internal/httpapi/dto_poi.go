package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ---------------------------------------------------------------------------
// POI & pengumuman
// ---------------------------------------------------------------------------

type poiDTO struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Category domain.POICategory `json:"category"`
	Island   string             `json:"island"`
	Address  string             `json:"address"`
	Lat      float64            `json:"lat"`
	Lng      float64            `json:"lng"`
}

type poiListDTO struct {
	Items   []poiDTO `json:"items"`
	Islands []string `json:"islands"`
}

// poiPageDTO adalah respons daftar POI admin yang terpaginasi.
type poiPageDTO struct {
	Items  []poiDTO `json:"items"`
	Total  int      `json:"total"`
	Limit  int      `json:"limit"`
	Offset int      `json:"offset"`
}

func toPOIDTO(poi domain.POI) poiDTO {
	return poiDTO{
		ID: poi.ID, Name: poi.Name, Category: poi.Category, Island: poi.Island,
		Address: poi.Address, Lat: poi.Point.Lat, Lng: poi.Point.Lng,
	}
}

func toPOIDTOs(items []domain.POI) []poiDTO {
	out := make([]poiDTO, 0, len(items))
	for _, poi := range items {
		out = append(out, toPOIDTO(poi))
	}
	return out
}

type announcementDTO struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	Audience    string    `json:"audience"`
	Severity    string    `json:"severity"`
	Active      bool      `json:"active"`
	PublishedAt time.Time `json:"published_at"`
}

type announcementListDTO struct {
	Items []announcementDTO `json:"items"`
}

func toAnnouncementDTOs(items []domain.Announcement) []announcementDTO {
	out := make([]announcementDTO, 0, len(items))
	for _, item := range items {
		out = append(out, toAnnouncementDTO(item))
	}
	return out
}

func toAnnouncementDTO(item domain.Announcement) announcementDTO {
	return announcementDTO{
		ID: item.ID, Title: item.Title, Body: item.Body, Audience: item.Audience,
		Severity: item.Severity, Active: item.Active, PublishedAt: item.PublishedAt,
	}
}
