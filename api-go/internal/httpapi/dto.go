// Package httpapi menyusun lapisan HTTP Taxi Talaud: DTO respons, handler,
// dan router chi. Bentuk respons dijaga agar sesuai docs/openapi.yaml.
package httpapi

import "github.com/jetamp/taxi-talaud/api-go/internal/domain"

// geometryPairs mengubah daftar titik menjadi array [lat, lng] untuk respons JSON.
func geometryPairs(points []domain.GeoPoint) [][2]float64 {
	out := make([][2]float64, 0, len(points))
	for _, point := range points {
		out = append(out, [2]float64{point.Lat, point.Lng})
	}
	return out
}
