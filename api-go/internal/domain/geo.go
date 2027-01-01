package domain

import (
	"fmt"
	"math"
	"time"
)

// GeofenceNameTalaud adalah nama geofence default kabupaten pada tabel geofences.
const GeofenceNameTalaud = "TALAUD"

// GeoPoint adalah koordinat WGS84 sederhana.
type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Valid memastikan koordinat berada pada rentang yang mungkin dan bukan titik nol.
func (p GeoPoint) Valid() bool {
	if math.IsNaN(p.Lat) || math.IsNaN(p.Lng) {
		return false
	}
	if p.Lat < -90 || p.Lat > 90 || p.Lng < -180 || p.Lng > 180 {
		return false
	}
	// (0,0) hampir selalu berarti koordinat belum terisi / GPS gagal.
	return !(p.Lat == 0 && p.Lng == 0)
}

// BoundingBox adalah kotak pembatas untuk penyaring cepat sebelum uji polygon.
type BoundingBox struct {
	MinLat float64 `json:"min_lat"`
	MinLng float64 `json:"min_lng"`
	MaxLat float64 `json:"max_lat"`
	MaxLng float64 `json:"max_lng"`
}

// Valid memastikan kotak pembatas tersusun benar.
func (b BoundingBox) Valid() bool {
	return b.MinLat < b.MaxLat && b.MinLng < b.MaxLng
}

// Contains menguji apakah titik berada di dalam kotak pembatas.
func (b BoundingBox) Contains(p GeoPoint) bool {
	return p.Lat >= b.MinLat && p.Lat <= b.MaxLat && p.Lng >= b.MinLng && p.Lng <= b.MaxLng
}

// Polygon adalah cincin tertutup berisi titik-titik WGS84.
type Polygon []GeoPoint

// Contains menguji titik terhadap polygon dengan algoritma ray casting.
// Titik tepat di tepi diperlakukan sebagai di dalam.
func (p Polygon) Contains(pt GeoPoint) bool {
	if len(p) < 3 {
		return false
	}
	inside := false
	x, y := pt.Lng, pt.Lat

	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		xi, yi := p[i].Lng, p[i].Lat
		xj, yj := p[j].Lng, p[j].Lat

		if pointOnSegment(x, y, xi, yi, xj, yj) {
			return true
		}
		if (yi > y) != (yj > y) {
			atX := (xj-xi)*(y-yi)/(yj-yi) + xi
			if x < atX {
				inside = !inside
			}
		}
	}
	return inside
}

// pointOnSegment menguji apakah titik (x,y) terletak pada segmen (xi,yi)-(xj,yj)
// memakai toleransi kecil untuk mengakomodasi pembulatan float.
func pointOnSegment(x, y, xi, yi, xj, yj float64) bool {
	const eps = 1e-9
	cross := (x-xi)*(yj-yi) - (y-yi)*(xj-xi)
	if math.Abs(cross) > eps {
		return false
	}
	if x < math.Min(xi, xj)-eps || x > math.Max(xi, xj)+eps {
		return false
	}
	if y < math.Min(yi, yj)-eps || y > math.Max(yi, yj)+eps {
		return false
	}
	return true
}

// Geofence adalah gabungan beberapa polygon (multi-pulau) beserta kotak pembatas.
type Geofence struct {
	Name      string
	BBox      BoundingBox
	Polygons  []Polygon
	Active    bool
	UpdatedAt time.Time
}

// Contains melaporkan apakah titik berada di dalam wilayah geofence.
// Kotak pembatas dievaluasi lebih dulu agar kasus di luar wilayah cepat ditolak.
func (g Geofence) Contains(p GeoPoint) bool {
	if !p.Valid() {
		return false
	}
	if g.BBox.Valid() && !g.BBox.Contains(p) {
		return false
	}
	if len(g.Polygons) == 0 {
		// Tanpa polygon, kotak pembatas yang berlaku sebagai batas wilayah.
		return g.BBox.Valid()
	}
	for _, poly := range g.Polygons {
		if poly.Contains(p) {
			return true
		}
	}
	return false
}

const earthRadiusKM = 6371.0088

// HaversineKM menghitung jarak lingkaran besar antara dua titik dalam kilometer.
func HaversineKM(a, b GeoPoint) float64 {
	lat1 := a.Lat * math.Pi / 180
	lat2 := b.Lat * math.Pi / 180
	dLat := (b.Lat - a.Lat) * math.Pi / 180
	dLng := (b.Lng - a.Lng) * math.Pi / 180

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusKM * math.Asin(math.Min(1, math.Sqrt(h)))
}

// RouteMetrics adalah hasil perhitungan rute: jarak, durasi, dan (opsional) geometri jalur.
type RouteMetrics struct {
	DistanceKM  float64
	DurationMin float64
	Geometry    []GeoPoint
}

// RoadFactorDefault mengoreksi jarak garis lurus menjadi perkiraan jarak tempuh
// jalan di Talaud (jalan pesisir yang memutar mengelilingi pulau).
const RoadFactorDefault = 1.35

// EstimatedRideKM mengubah jarak garis lurus menjadi perkiraan jarak tempuh.
func EstimatedRideKM(from, to GeoPoint) float64 {
	return roundTo(HaversineKM(from, to)*RoadFactorDefault, 3)
}

// EstimatedRideMinutes memperkirakan durasi tempuh dengan asumsi kecepatan rata-rata
// kendaraan di jalan kabupaten.
func EstimatedRideMinutes(distanceKM, averageSpeedKMH float64) float64 {
	if averageSpeedKMH <= 0 {
		averageSpeedKMH = 28
	}
	return roundTo(distanceKM/averageSpeedKMH*60, 2)
}

func roundTo(value float64, digits int) float64 {
	factor := math.Pow(10, float64(digits))
	return math.Round(value*factor) / factor
}

// String memudahkan log koordinat.
func (p GeoPoint) String() string {
	return fmt.Sprintf("(%.6f, %.6f)", p.Lat, p.Lng)
}
