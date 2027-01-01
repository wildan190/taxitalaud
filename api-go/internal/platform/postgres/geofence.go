package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// GeofenceRepository menyimpan batas wilayah pada PostgreSQL.
type GeofenceRepository struct {
	db *sql.DB
}

// NewGeofenceRepository membuat penyimpanan batas wilayah baru.
func NewGeofenceRepository(db *sql.DB) *GeofenceRepository {
	return &GeofenceRepository{db: db}
}

var _ domain.GeofenceRepository = (*GeofenceRepository)(nil)

// ByName mengambil geofence berdasarkan namanya dan mengurai GeoJSON polygon.
func (r *GeofenceRepository) ByName(ctx context.Context, name string) (*domain.Geofence, error) {
	const query = `
		SELECT name, ST_AsGeoJSON(area), min_lat, min_lng, max_lat, max_lng, active, updated_at
		FROM geofences
		WHERE name = $1`

	var (
		geofence domain.Geofence
		geoJSON  string
	)
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&geofence.Name, &geoJSON, &geofence.BBox.MinLat, &geofence.BBox.MinLng,
		&geofence.BBox.MaxLat, &geofence.BBox.MaxLng, &geofence.Active, &geofence.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("geofence")
	}
	if err != nil {
		return nil, fmt.Errorf("baca geofence: %w", err)
	}

	var multi struct {
		Type        string          `json:"type"`
		Coordinates [][][][]float64 `json:"coordinates"`
	}
	if err := json.Unmarshal([]byte(geoJSON), &multi); err != nil {
		return nil, fmt.Errorf("urai geojson geofence: %w", err)
	}

	polygons := make([]domain.Polygon, 0, len(multi.Coordinates))
	for _, polygonCoords := range multi.Coordinates {
		for _, ring := range polygonCoords {
			polygon := make(domain.Polygon, 0, len(ring))
			for _, coord := range ring {
				if len(coord) < 2 {
					continue
				}
				polygon = append(polygon, domain.GeoPoint{Lat: coord[1], Lng: coord[0]})
			}
			if len(polygon) > 0 {
				polygons = append(polygons, polygon)
			}
		}
	}
	geofence.Polygons = polygons
	return &geofence, nil
}

// Save menyisipkan atau memperbarui geofence beserta polygon-nya.
func (r *GeofenceRepository) Save(ctx context.Context, g *domain.Geofence, updatedBy string) error {
	const query = `
		INSERT INTO geofences (name, area, min_lat, min_lng, max_lat, max_lng, active, updated_by, updated_at)
		VALUES ($1, $2::geography, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, now())
		ON CONFLICT (name) DO UPDATE SET
			area       = EXCLUDED.area,
			min_lat    = EXCLUDED.min_lat,
			min_lng    = EXCLUDED.min_lng,
			max_lat    = EXCLUDED.max_lat,
			max_lng    = EXCLUDED.max_lng,
			active     = EXCLUDED.active,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()`
	if _, err := r.db.ExecContext(ctx, query,
		g.Name, geofenceWKT(g.Polygons), g.BBox.MinLat, g.BBox.MinLng,
		g.BBox.MaxLat, g.BBox.MaxLng, g.Active, updatedBy,
	); err != nil {
		return fmt.Errorf("simpan geofence: %w", err)
	}
	return nil
}

// geofenceWKT menyusun literal WKT MULTIPOLYGON dari daftar polygon domain.
func geofenceWKT(polygons []domain.Polygon) string {
	var builder strings.Builder
	builder.WriteString("MULTIPOLYGON(")
	for i, polygon := range polygons {
		if i > 0 {
			builder.WriteString(",")
		}
		builder.WriteString("((")
		for j, point := range polygon {
			if j > 0 {
				builder.WriteString(",")
			}
			fmt.Fprintf(&builder, "%g %g", point.Lng, point.Lat)
		}
		builder.WriteString("))")
	}
	builder.WriteString(")")
	return builder.String()
}
