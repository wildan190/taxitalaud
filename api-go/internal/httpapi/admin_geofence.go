package httpapi

import (
	"net/http"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// adminGeofence mengembalikan konfigurasi geofence yang berlaku.
func (s *server) adminGeofence(w http.ResponseWriter, r *http.Request) {
	geofence, err := s.deps.Admin.Geofence(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toGeofenceDTO(geofence))
}

type adminGeofenceBody struct {
	Polygons [][][2]float64 `json:"polygons"`
	BBox     *bboxDTO       `json:"bbox"`
}

// adminSaveGeofence menyimpan polygon geofence Talaud yang baru.
func (s *server) adminSaveGeofence(w http.ResponseWriter, r *http.Request) {
	var body adminGeofenceBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}

	polygons := make([]domain.Polygon, 0, len(body.Polygons))
	for _, ring := range body.Polygons {
		polygon := make(domain.Polygon, 0, len(ring))
		for _, point := range ring {
			polygon = append(polygon, domain.GeoPoint{Lat: point[0], Lng: point[1]})
		}
		polygons = append(polygons, polygon)
	}

	input := &domain.Geofence{Name: domain.GeofenceNameTalaud, Polygons: polygons}
	if body.BBox != nil {
		input.BBox = domain.BoundingBox{
			MinLat: body.BBox.MinLat, MinLng: body.BBox.MinLng,
			MaxLat: body.BBox.MaxLat, MaxLng: body.BBox.MaxLng,
		}
	}

	updated, err := s.deps.Admin.SaveGeofence(r.Context(), adminActor(r), input)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toGeofenceDTO(updated))
}
