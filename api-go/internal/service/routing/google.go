package routing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// googleRoutesEndpoint adalah endpoint Google Routes API (v2 computeRoutes).
const googleRoutesEndpoint = "https://routes.googleapis.com/directions/v2:computeRoutes"

// googleFieldMask membatasi field balasan agar respons ringkas: hanya jarak,
// durasi, dan geometri (polyline) yang dipakai perhitungan tarif & peta.
const googleFieldMask = "routes.distanceMeters,routes.duration,routes.polyline.encodedPolyline"

// GoogleRoutes adalah klien perutean Google Maps Platform. Dipakai bila API key
// Google tersedia agar jarak/durasi mengikuti jaringan jalan & lalu lintas nyata.
type GoogleRoutes struct {
	apiKey string
	client *http.Client
	log    *slog.Logger
}

// NewGoogleRoutes membuat klien Google Routes. Bila apiKey kosong, Route akan
// mengembalikan galat sehingga pemanggil dapat memakai cadangan (OSRM).
func NewGoogleRoutes(apiKey string, log *slog.Logger) *GoogleRoutes {
	if log == nil {
		log = slog.Default()
	}
	return &GoogleRoutes{
		apiKey: strings.TrimSpace(apiKey),
		client: &http.Client{Timeout: 8 * time.Second},
		log:    log,
	}
}

// googleRoutesRequest adalah badan permintaan computeRoutes.
type googleRoutesRequest struct {
	Origin      googleWaypoint `json:"origin"`
	Destination googleWaypoint `json:"destination"`
	TravelMode  string         `json:"travelMode"`
	Units       string         `json:"units"`
}

type googleWaypoint struct {
	Location googleLocation `json:"location"`
}

type googleLocation struct {
	LatLng googleLatLng `json:"latLng"`
}

type googleLatLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// googleRoutesResponse memuat bagian balasan yang dipakai.
type googleRoutesResponse struct {
	Routes []struct {
		DistanceMeters int `json:"distanceMeters"`
		Duration       string `json:"duration"`
		Polyline       struct {
			EncodedPolyline string `json:"encodedPolyline"`
		} `json:"polyline"`
	} `json:"routes"`
}

// Route menghitung rute berkendara memakai Google Routes API.
func (g *GoogleRoutes) Route(ctx context.Context, from, to domain.GeoPoint) (domain.RouteMetrics, error) {
	if g.apiKey == "" {
		return domain.RouteMetrics{}, fmt.Errorf("routing: google routes api key belum dikonfigurasi")
	}
	payload := googleRoutesRequest{
		Origin:      googleWaypoint{Location: googleLocation{LatLng: googleLatLng{Latitude: from.Lat, Longitude: from.Lng}}},
		Destination: googleWaypoint{Location: googleLocation{LatLng: googleLatLng{Latitude: to.Lat, Longitude: to.Lng}}},
		TravelMode:  "DRIVE",
		Units:       "METRIC",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return domain.RouteMetrics{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleRoutesEndpoint, bytes.NewReader(body))
	if err != nil {
		return domain.RouteMetrics{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", g.apiKey)
	req.Header.Set("X-Goog-FieldMask", googleFieldMask)

	resp, err := g.client.Do(req)
	if err != nil {
		g.warn(err)
		return domain.RouteMetrics{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("routing: google status HTTP %d", resp.StatusCode)
		g.warn(err)
		return domain.RouteMetrics{}, err
	}

	var raw googleRoutesResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&raw); err != nil {
		wrapped := fmt.Errorf("routing: respons google tidak valid: %w", err)
		g.warn(wrapped)
		return domain.RouteMetrics{}, wrapped
	}
	if len(raw.Routes) == 0 || raw.Routes[0].DistanceMeters <= 0 {
		err := fmt.Errorf("routing: google tidak menemukan rute")
		g.warn(err)
		return domain.RouteMetrics{}, err
	}

	route := raw.Routes[0]
	return domain.RouteMetrics{
		DistanceKM:  round(float64(route.DistanceMeters)/1000, 3),
		DurationMin: round(parseDurationSeconds(route.Duration)/60, 2),
		Geometry:    simplifyGeometry(decodePolyline(route.Polyline.EncodedPolyline), maxGeometryPoints),
	}, nil
}

// parseDurationSeconds mengubah durasi Google ("1234s") menjadi detik.
func parseDurationSeconds(duration string) float64 {
	seconds, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(duration), "s"), 64)
	if err != nil {
		return 0
	}
	return seconds
}

// decodePolyline menguraikan encoded polyline Google menjadi titik koordinat.
// Algoritma: setiap nilai delta dikodekan basis-64 dengan bit lanjutan (0x20).
func decodePolyline(encoded string) []domain.GeoPoint {
	if encoded == "" {
		return []domain.GeoPoint{}
	}
	var points []domain.GeoPoint
	index, lat, lng := 0, 0, 0
	for index < len(encoded) {
		var result, shift int
		for {
			if index >= len(encoded) {
				return points
			}
			b := int(encoded[index]) - 63
			index++
			result |= (b & 0x1f) << shift
			shift += 5
			if b < 0x20 {
				break
			}
		}
		if result&1 != 0 {
			lat += ^(result >> 1)
		} else {
			lat += result >> 1
		}

		result, shift = 0, 0
		for {
			if index >= len(encoded) {
				return points
			}
			b := int(encoded[index]) - 63
			index++
			result |= (b & 0x1f) << shift
			shift += 5
			if b < 0x20 {
				break
			}
		}
		if result&1 != 0 {
			lng += ^(result >> 1)
		} else {
			lng += result >> 1
		}
		points = append(points, domain.GeoPoint{Lat: float64(lat) / 1e5, Lng: float64(lng) / 1e5})
	}
	return points
}

func (g *GoogleRoutes) warn(err error) {
	g.log.Warn("permintaan rute Google gagal", "error", err)
}
