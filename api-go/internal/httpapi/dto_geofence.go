package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ---------------------------------------------------------------------------
// Geofence
// ---------------------------------------------------------------------------

type bboxDTO struct {
	MinLat float64 `json:"min_lat"`
	MinLng float64 `json:"min_lng"`
	MaxLat float64 `json:"max_lat"`
	MaxLng float64 `json:"max_lng"`
}

type geofenceDTO struct {
	Name      string         `json:"name"`
	BBox      bboxDTO        `json:"bbox"`
	Polygons  [][][2]float64 `json:"polygons"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func toGeofenceDTO(g *domain.Geofence) geofenceDTO {
	polygons := make([][][2]float64, 0, len(g.Polygons))
	for _, polygon := range g.Polygons {
		ring := make([][2]float64, 0, len(polygon))
		for _, point := range polygon {
			ring = append(ring, [2]float64{point.Lat, point.Lng})
		}
		polygons = append(polygons, ring)
	}
	return geofenceDTO{
		Name: g.Name,
		BBox: bboxDTO{
			MinLat: g.BBox.MinLat,
			MinLng: g.BBox.MinLng,
			MaxLat: g.BBox.MaxLat,
			MaxLng: g.BBox.MaxLng,
		},
		Polygons:  polygons,
		UpdatedAt: g.UpdatedAt,
	}
}
