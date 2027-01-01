package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
)

// adminPOIs mengembalikan daftar titik penting (termasuk nonaktif) untuk admin.
func (s *server) adminPOIs(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 200)
	offset := queryInt(r, "offset", 0, 0)

	items, total, err := s.deps.Admin.POIs(r.Context(), limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, poiPageDTO{
		Items: toPOIDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}

type adminPOIBody struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Island   string  `json:"island"`
	Address  string  `json:"address"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
}

// adminCreatePOI membuat titik penting baru.
func (s *server) adminCreatePOI(w http.ResponseWriter, r *http.Request) {
	var body adminPOIBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	poi, err := s.deps.Admin.CreatePOI(r.Context(), adminActor(r), admin.POIInput{
		Name: body.Name, Category: body.Category, Island: body.Island,
		Address: body.Address, Lat: body.Lat, Lng: body.Lng,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toPOIDTO(*poi))
}

// adminUpdatePOI mengubah titik penting yang sudah ada.
func (s *server) adminUpdatePOI(w http.ResponseWriter, r *http.Request) {
	var body adminPOIBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	poi, err := s.deps.Admin.UpdatePOI(r.Context(), adminActor(r), chi.URLParam(r, "poiId"), admin.POIInput{
		Name: body.Name, Category: body.Category, Island: body.Island,
		Address: body.Address, Lat: body.Lat, Lng: body.Lng,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPOIDTO(*poi))
}

// adminDeletePOI menghapus titik penting.
func (s *server) adminDeletePOI(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Admin.DeletePOI(r.Context(), adminActor(r), chi.URLParam(r, "poiId")); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
