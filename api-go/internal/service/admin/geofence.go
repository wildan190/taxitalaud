package admin

import (
	"context"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Geofence mengambil konfigurasi batas wilayah Talaud yang berlaku.
func (s *Service) Geofence(ctx context.Context) (*domain.Geofence, error) {
	return s.geofence.Current(ctx)
}

// SaveGeofence menyimpan polygon geofence baru dan menyegarkan cache.
func (s *Service) SaveGeofence(ctx context.Context, actor Actor, geofenceInput *domain.Geofence) (*domain.Geofence, error) {
	if err := s.geofence.Save(ctx, geofenceInput, actor.ID); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "geofence.update", "geofence", geofenceInput.Name, nil, map[string]any{
		"polygons": len(geofenceInput.Polygons),
	})
	return s.geofence.Current(ctx)
}
