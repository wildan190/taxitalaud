// Package routing menghitung jarak tempuh dan durasi perjalanan memakai OSRM
// (Open Source Routing Machine), layanan perutean gratis berbasis data
// OpenStreetMap. Tidak memerlukan API key.
package routing

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

const (
	// defaultTimeout membatasi lama menunggu balasan server OSRM agar request
	// pengguna tidak tertahan saat layanan perutean lambat atau tidak tersedia.
	defaultTimeout = 5 * time.Second
	// maxResponseBytes membatasi ukuran balasan yang dibaca.
	maxResponseBytes = 1 << 20
	// maxGeometryPoints membatasi jumlah titik geometri agar payload yang
	// dikirim ke klien tetap terkendali. Geometri yang lebih panjang disederhanakan.
	maxGeometryPoints = 2000
)

// OSRM adalah klien HTTP untuk endpoint /route/v1/driving milik OSRM.
type OSRM struct {
	baseURL string
	client  *http.Client
	log     *slog.Logger
}

// NewOSRM membuat klien OSRM. baseURL boleh menunjuk ke server demo publik
// (https://router.project-osrm.org) atau instance OSRM yang dihosting sendiri.
func NewOSRM(baseURL string, log *slog.Logger) *OSRM {
	if log == nil {
		log = slog.Default()
	}
	return &OSRM{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		client:  &http.Client{Timeout: defaultTimeout},
		log:     log,
	}
}

// Route mengembalikan metrik rute berkendara (jarak km, durasi menit, dan
// geometri jalur) dari titik asal ke titik tujuan sesuai jaringan jalan
// OpenStreetMap. Bila balasan OSRM tidak memuat geometri, Geometry
// dikembalikan kosong (bukan galat).
func (o *OSRM) Route(ctx context.Context, from, to domain.GeoPoint) (domain.RouteMetrics, error) {
	// OSRM memakai urutan koordinat lng,lat.
	coords := fmt.Sprintf("%f,%f;%f,%f", from.Lng, from.Lat, to.Lng, to.Lat)
	endpoint := fmt.Sprintf("%s/route/v1/driving/%s?overview=full&geometries=geojson", o.baseURL, coords)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return domain.RouteMetrics{}, err
	}
	resp, err := o.client.Do(req)
	if err != nil {
		o.warn(err)
		return domain.RouteMetrics{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("osrm: status %d", resp.StatusCode)
		o.warn(err)
		return domain.RouteMetrics{}, err
	}

	var payload struct {
		Code   string `json:"code"`
		Routes []struct {
			Distance float64 `json:"distance"`
			Duration float64 `json:"duration"`
			Geometry struct {
				Coordinates [][]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"routes"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&payload); err != nil {
		o.warn(err)
		return domain.RouteMetrics{}, fmt.Errorf("osrm: respons tidak valid: %w", err)
	}
	if payload.Code != "Ok" || len(payload.Routes) == 0 {
		err := fmt.Errorf("osrm: rute tidak ditemukan (code %q)", payload.Code)
		o.warn(err)
		return domain.RouteMetrics{}, err
	}

	// Distance dalam meter, duration dalam detik.
	route := payload.Routes[0]
	if route.Distance <= 0 || route.Duration <= 0 {
		err := fmt.Errorf("osrm: metrik rute tidak valid")
		o.warn(err)
		return domain.RouteMetrics{}, err
	}
	return domain.RouteMetrics{
		DistanceKM:  round(route.Distance/1000, 3),
		DurationMin: round(route.Duration/60, 2),
		Geometry:    geometryFromGeoJSON(route.Geometry.Coordinates),
	}, nil
}

// geometryFromGeoJSON mengubah koordinat GeoJSON OSRM ([[lng,lat],...]) menjadi
// []domain.GeoPoint lalu menyederhanakannya bila jumlah titik melebihi batas.
func geometryFromGeoJSON(coordinates [][]float64) []domain.GeoPoint {
	if len(coordinates) == 0 {
		return []domain.GeoPoint{}
	}
	points := make([]domain.GeoPoint, 0, len(coordinates))
	for _, coordinate := range coordinates {
		if len(coordinate) < 2 {
			continue
		}
		// GeoJSON memakai urutan lng,lat.
		points = append(points, domain.GeoPoint{Lat: coordinate[1], Lng: coordinate[0]})
	}
	return simplifyGeometry(points, maxGeometryPoints)
}

// simplifyGeometry menyederhanakan geometri agar jumlah titiknya tidak melebihi
// max. Titik diambil merata (langkah konstan) dengan titik pertama dan terakhir
// selalu dipertahankan agar jalur tetap utuh dari asal ke tujuan.
func simplifyGeometry(points []domain.GeoPoint, max int) []domain.GeoPoint {
	if max <= 0 || len(points) <= max {
		return points
	}
	step := float64(len(points)-1) / float64(max-1)
	out := make([]domain.GeoPoint, 0, max)
	for i := 0; i < max; i++ {
		index := int(math.Round(float64(i) * step))
		out = append(out, points[index])
	}
	return out
}

func (o *OSRM) warn(err error) {
	o.log.Warn("permintaan rute OSRM gagal", "error", err)
}

func round(value float64, digits int) float64 {
	factor := math.Pow(10, float64(digits))
	return math.Round(value*factor) / factor
}
