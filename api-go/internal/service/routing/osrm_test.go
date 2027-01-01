package routing

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

func loggerBisu() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestOSRMRouteMengubahMeterDanDetik(t *testing.T) {
	var requestedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":"Ok","routes":[{"distance":1500.4,"duration":185.9}]}`)
	}))
	defer server.Close()

	client := NewOSRM(server.URL, loggerBisu())
	metrics, err := client.Route(context.Background(),
		domain.GeoPoint{Lat: 4.0, Lng: 126.8}, domain.GeoPoint{Lat: 4.1, Lng: 126.9})
	if err != nil {
		t.Fatalf("Route mengembalikan galat: %v", err)
	}
	if metrics.DistanceKM != 1.5 {
		t.Fatalf("jarak = %.3f km, ingin 1.5", metrics.DistanceKM)
	}
	if metrics.DurationMin != 3.1 {
		t.Fatalf("durasi = %.2f menit, ingin 3.1", metrics.DurationMin)
	}
	// Tanpa geometri pada balasan, Geometry harus kosong (bukan galat).
	if metrics.Geometry == nil {
		t.Fatal("geometri nil, ingin slice kosong")
	}
	if len(metrics.Geometry) != 0 {
		t.Fatalf("panjang geometri = %d, ingin 0", len(metrics.Geometry))
	}
	// OSRM memakai urutan koordinat lng,lat.
	const wantPath = "/route/v1/driving/126.800000,4.000000;126.900000,4.100000"
	if requestedPath != wantPath {
		t.Fatalf("path = %q, ingin %q", requestedPath, wantPath)
	}
}

func TestOSRMRouteMengonversiGeometriGeoJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Koordinat GeoJSON berurutan lng,lat.
		_, _ = io.WriteString(w, `{"code":"Ok","routes":[{"distance":1200,"duration":120,"geometry":{"type":"LineString","coordinates":[[126.80,4.00],[126.81,4.01],[126.82,4.02]]}}]}`)
	}))
	defer server.Close()

	client := NewOSRM(server.URL, loggerBisu())
	metrics, err := client.Route(context.Background(),
		domain.GeoPoint{Lat: 4.0, Lng: 126.8}, domain.GeoPoint{Lat: 4.02, Lng: 126.82})
	if err != nil {
		t.Fatalf("Route mengembalikan galat: %v", err)
	}
	want := []domain.GeoPoint{
		{Lat: 4.00, Lng: 126.80},
		{Lat: 4.01, Lng: 126.81},
		{Lat: 4.02, Lng: 126.82},
	}
	if len(metrics.Geometry) != len(want) {
		t.Fatalf("panjang geometri = %d, ingin %d", len(metrics.Geometry), len(want))
	}
	for i, point := range want {
		if metrics.Geometry[i] != point {
			t.Fatalf("titik %d = %+v, ingin %+v", i, metrics.Geometry[i], point)
		}
	}
}

func TestOSRMRouteGagalSaatKodeBukanOk(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"code":"NoRoute","routes":[]}`)
	}))
	defer server.Close()

	client := NewOSRM(server.URL, loggerBisu())
	if _, err := client.Route(context.Background(), domain.GeoPoint{Lat: 4, Lng: 126}, domain.GeoPoint{Lat: 5, Lng: 127}); err == nil {
		t.Fatal("Route harus mengembalikan galat saat kode bukan Ok")
	}
}

func TestOSRMRouteGagalSaatStatusBukan200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewOSRM(server.URL, loggerBisu())
	if _, err := client.Route(context.Background(), domain.GeoPoint{Lat: 4, Lng: 126}, domain.GeoPoint{Lat: 5, Lng: 127}); err == nil {
		t.Fatal("Route harus mengembalikan galat saat status HTTP bukan 200")
	}
}

func TestOSRMRouteGagalSaatResponsTidakValid(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "bukan json")
	}))
	defer server.Close()

	client := NewOSRM(server.URL, loggerBisu())
	if _, err := client.Route(context.Background(), domain.GeoPoint{Lat: 4, Lng: 126}, domain.GeoPoint{Lat: 5, Lng: 127}); err == nil {
		t.Fatal("Route harus mengembalikan galat saat respons tidak dapat diparse")
	}
}
