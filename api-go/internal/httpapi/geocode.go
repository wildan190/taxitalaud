package httpapi

import (
	"net/http"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geocode"
)

// geoSearchResponse membungkus daftar hasil pencarian alamat.
type geoSearchResponse struct {
	Items []geocode.Place `json:"items"`
}

// geoSearch mencari lokasi berdasarkan kata kunci alamat (forward geocoding).
// Dipakai aplikasi agar pengguna memilih lokasi lewat alamat, bukan koordinat.
func (s *server) geoSearch(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(queryString(r, "q"))
	if query == "" {
		httpx.Error(w, r, domain.ErrValidation("kata kunci alamat wajib diisi"))
		return
	}
	limit := queryInt(r, "limit", 8, 20)
	places, err := s.deps.Geocode.Search(r.Context(), query, limit)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if places == nil {
		places = []geocode.Place{}
	}
	httpx.JSON(w, r, http.StatusOK, geoSearchResponse{Items: places})
}

// geoReverse menamai sebuah koordinat menjadi alamat (reverse geocoding).
// Dipakai untuk mengisi otomatis alamat dari posisi pin di peta.
func (s *server) geoReverse(w http.ResponseWriter, r *http.Request) {
	latRaw := queryString(r, "lat")
	lngRaw := queryString(r, "lng")
	if strings.TrimSpace(latRaw) == "" || strings.TrimSpace(lngRaw) == "" {
		httpx.Error(w, r, domain.ErrValidation("lat dan lng wajib diisi"))
		return
	}
	point := domain.GeoPoint{
		Lat: queryFloat(r, "lat", 0),
		Lng: queryFloat(r, "lng", 0),
	}
	place, err := s.deps.Geocode.Reverse(r.Context(), point)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, place)
}

// geoRoute menghitung rute berkendara antara dua titik. Dipakai klien untuk
// menggambar garis rute navigasi (mis. driver menuju titik jemput/tujuan).
func (s *server) geoRoute(w http.ResponseWriter, r *http.Request) {
	from := domain.GeoPoint{
		Lat: queryFloat(r, "from_lat", 0),
		Lng: queryFloat(r, "from_lng", 0),
	}
	to := domain.GeoPoint{
		Lat: queryFloat(r, "to_lat", 0),
		Lng: queryFloat(r, "to_lng", 0),
	}
	metrics, err := s.deps.Trips.RouteBetween(r.Context(), from, to)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripRouteResponse{
		DistanceKM:  metrics.DistanceKM,
		DurationMin: metrics.DurationMin,
		Geometry:    geometryPairs(metrics.Geometry),
	})
}
