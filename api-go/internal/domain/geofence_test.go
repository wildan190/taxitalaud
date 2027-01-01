package domain

import "testing"

// talaudGeofence menyusun geofence contoh dari polygon kasar Talaud.
// Koordinatnya disalin dari migrations/0002_geofence_talaud.up.sql.
func talaudGeofence() Geofence {
	return Geofence{
		Name: GeofenceNameTalaud,
		BBox: BoundingBox{MinLat: 3.63, MinLng: 126.55, MaxLat: 5.60, MaxLng: 127.17},
		Polygons: []Polygon{
			{ // Karakelang/utama
				{Lat: 3.88, Lng: 126.62}, {Lat: 3.86, Lng: 126.72}, {Lat: 3.95, Lng: 126.80},
				{Lat: 4.06, Lng: 126.90}, {Lat: 4.18, Lng: 126.88}, {Lat: 4.30, Lng: 126.83},
				{Lat: 4.40, Lng: 126.78}, {Lat: 4.45, Lng: 126.72}, {Lat: 4.36, Lng: 126.66},
				{Lat: 4.22, Lng: 126.64}, {Lat: 4.06, Lng: 126.61}, {Lat: 3.88, Lng: 126.62},
			},
			{ // pulau timur laut
				{Lat: 4.58, Lng: 126.95}, {Lat: 4.58, Lng: 127.10}, {Lat: 4.72, Lng: 127.15},
				{Lat: 4.86, Lng: 127.05}, {Lat: 4.80, Lng: 126.96},
			},
			{ // Miangas
				{Lat: 5.54, Lng: 126.57}, {Lat: 5.54, Lng: 126.61}, {Lat: 5.58, Lng: 126.62},
				{Lat: 5.59, Lng: 126.58}, {Lat: 5.57, Lng: 126.56},
			},
		},
	}
}

func TestGeofenceContains(t *testing.T) {
	geofence := talaudGeofence()

	cases := []struct {
		name  string
		point GeoPoint
		want  bool
	}{
		{"di dalam pulau utama", GeoPoint{Lat: 4.12, Lng: 126.74}, true},
		{"di dalam pulau timur laut", GeoPoint{Lat: 4.70, Lng: 127.05}, true},
		{"di dalam pulau terluar (Miangas)", GeoPoint{Lat: 5.56, Lng: 126.59}, true},
		{"di luar bbox - Manado", GeoPoint{Lat: 1.47, Lng: 124.84}, false},
		{"di luar bbox - Filipina", GeoPoint{Lat: 6.90, Lng: 126.60}, false},
		{"di dalam bbox tapi di luar polygon", GeoPoint{Lat: 5.50, Lng: 127.00}, false},
		{"koordinat nol", GeoPoint{Lat: 0, Lng: 0}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := geofence.Contains(tc.point); got != tc.want {
				t.Fatalf("Contains(%v) = %v, ingin %v", tc.point, got, tc.want)
			}
		})
	}
}

func TestGeofenceWithoutPolygonsFallsBackToBBox(t *testing.T) {
	geofence := Geofence{BBox: BoundingBox{MinLat: 3.63, MinLng: 126.55, MaxLat: 5.60, MaxLng: 127.17}}

	if !geofence.Contains(GeoPoint{Lat: 4.12, Lng: 126.74}) {
		t.Fatal("titik di dalam bbox harus dianggap di dalam wilayah bila polygon kosong")
	}
	if geofence.Contains(GeoPoint{Lat: 1.47, Lng: 124.84}) {
		t.Fatal("titik di luar bbox harus dianggap di luar wilayah")
	}
}

func TestEstimatedRideDistanceAppliesRoadFactor(t *testing.T) {
	from := GeoPoint{Lat: 4.06, Lng: 126.68}
	to := GeoPoint{Lat: 4.20, Lng: 126.75}

	straight := HaversineKM(from, to)
	estimated := EstimatedRideKM(from, to)

	if estimated <= straight {
		t.Fatalf("jarak tempuh (%.3f) harus lebih besar dari jarak garis lurus (%.3f)", estimated, straight)
	}
	if estimated != roundTo(straight*RoadFactorDefault, 3) {
		t.Fatalf("EstimatedRideKM = %.3f, tidak sesuai road factor", estimated)
	}
}
