package httpapi

import (
	"net/http"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// publicGeofence mengembalikan batas wilayah Talaud yang berlaku.
func (s *server) publicGeofence(w http.ResponseWriter, r *http.Request) {
	geofence, err := s.deps.Geofence.Current(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toGeofenceDTO(geofence))
}

// listPOIs mengembalikan titik penting, dengan dukungan pencarian sekitar.
func (s *server) listPOIs(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50, 200)

	var (
		items []domain.POI
		err   error
	)
	if near := queryString(r, "near"); near != "" {
		center, parseErr := parseNear(near)
		if parseErr != nil {
			httpx.Error(w, r, parseErr)
			return
		}
		items, err = s.deps.POIs.Nearby(r.Context(), center, queryFloat(r, "radius_km", 5), limit)
	} else {
		category := domain.POICategory(upperOrEmpty(r, "category"))
		if category != "" && !category.Valid() {
			httpx.Error(w, r, domain.ErrValidation("kategori poi tidak dikenal"))
			return
		}
		items, err = s.deps.POIs.List(r.Context(), queryString(r, "island"), category, queryString(r, "q"), limit)
	}
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	islands, err := s.deps.POIs.Islands(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if islands == nil {
		islands = []string{}
	}
	httpx.JSON(w, r, http.StatusOK, poiListDTO{Items: toPOIDTOs(items), Islands: islands})
}

// listAnnouncements mengembalikan pengumuman untuk peran aktif pemanggil.
func (s *server) listAnnouncements(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 100)
	user := authUser(r)

	audience := ""
	switch user.ActiveRole {
	case domain.RolePassenger, domain.RoleDriver:
		audience = string(user.ActiveRole)
	}
	items, err := s.deps.Announcements.List(r.Context(), audience, true, limit)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, announcementListDTO{Items: toAnnouncementDTOs(items)})
}
