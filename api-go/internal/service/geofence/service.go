// Package geofence memvalidasi koordinat terhadap batas wilayah Kabupaten
// Kepulauan Talaud. Geofence dimuat dari PostgreSQL dan di-cache singkat agar
// setiap permintaan berkoordinat tidak selalu menekan database.
package geofence

import (
	"context"
	"sync"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// DefaultTTL adalah masa berlaku cache geofence.
const DefaultTTL = 60 * time.Second

// Service memuat, meng-cache, dan memperbarui geofence aktif.
type Service struct {
	repo  domain.GeofenceRepository
	clock domain.Clock
	ttl   time.Duration

	mu        sync.RWMutex
	cached    *domain.Geofence
	expiresAt time.Time
}

// New membuat layanan geofence baru.
func New(repo domain.GeofenceRepository, clock domain.Clock, ttl time.Duration) *Service {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &Service{repo: repo, clock: clock, ttl: ttl}
}

// Current mengembalikan geofence aktif, memakai cache bila masih berlaku.
func (s *Service) Current(ctx context.Context) (*domain.Geofence, error) {
	now := s.clock.Now()

	s.mu.RLock()
	if s.cached != nil && now.Before(s.expiresAt) {
		cached := s.cached
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	geofence, err := s.repo.ByName(ctx, domain.GeofenceNameTalaud)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.cached = geofence
	s.expiresAt = now.Add(s.ttl)
	s.mu.Unlock()
	return geofence, nil
}

// Invalidate membuang cache, dipakai setelah admin memperbarui geofence.
func (s *Service) Invalidate() {
	s.mu.Lock()
	s.cached = nil
	s.expiresAt = time.Time{}
	s.mu.Unlock()
}

// Contains menguji apakah satu titik berada di dalam wilayah Talaud.
func (s *Service) Contains(ctx context.Context, p domain.GeoPoint) (bool, error) {
	geofence, err := s.Current(ctx)
	if err != nil {
		return false, err
	}
	return geofence.Contains(p), nil
}

// EnsureInside mengembalikan kesalahan OUTSIDE_TALAUD_GEOFENCE bila ada titik
// di luar wilayah. Titik tidak valid (termasuk 0,0) dianggap di luar wilayah.
func (s *Service) EnsureInside(ctx context.Context, points ...domain.GeoPoint) error {
	geofence, err := s.Current(ctx)
	if err != nil {
		return err
	}

	outside := make([]domain.GeoPoint, 0, len(points))
	for _, point := range points {
		if !point.Valid() || !geofence.Contains(point) {
			outside = append(outside, point)
		}
	}
	if len(outside) > 0 {
		return domain.ErrOutsideTalaud(outside)
	}
	return nil
}

// Save memvalidasi lalu menyimpan polygon geofence dan menyegarkan cache.
func (s *Service) Save(ctx context.Context, geofence *domain.Geofence, updatedBy string) error {
	if geofence == nil {
		return domain.ErrValidation("data geofence wajib diisi")
	}
	if geofence.Name == "" {
		geofence.Name = domain.GeofenceNameTalaud
	}
	if err := validatePolygons(geofence.Polygons); err != nil {
		return err
	}
	if !geofence.BBox.Valid() {
		geofence.BBox = BoundingBoxOf(geofence.Polygons)
	}
	if !geofence.BBox.Valid() {
		return domain.ErrValidation("kotak pembatas geofence tidak valid")
	}
	if err := s.repo.Save(ctx, geofence, updatedBy); err != nil {
		return err
	}
	s.Invalidate()
	return nil
}

// BoundingBoxOf menghitung kotak pembatas dari sekumpulan polygon.
func BoundingBoxOf(polygons []domain.Polygon) domain.BoundingBox {
	box := domain.BoundingBox{}
	first := true
	for _, polygon := range polygons {
		for _, point := range polygon {
			if first {
				box = domain.BoundingBox{
					MinLat: point.Lat, MaxLat: point.Lat,
					MinLng: point.Lng, MaxLng: point.Lng,
				}
				first = false
				continue
			}
			box.MinLat = min(box.MinLat, point.Lat)
			box.MaxLat = max(box.MaxLat, point.Lat)
			box.MinLng = min(box.MinLng, point.Lng)
			box.MaxLng = max(box.MaxLng, point.Lng)
		}
	}
	return box
}

func validatePolygons(polygons []domain.Polygon) error {
	if len(polygons) == 0 {
		return domain.ErrValidation("minimal satu polygon geofence diperlukan")
	}
	for index, polygon := range polygons {
		if len(polygon) < 3 {
			return domain.ErrValidation("setiap polygon geofence minimal tiga titik")
		}
		for _, point := range polygon {
			if point.Lat < -90 || point.Lat > 90 || point.Lng < -180 || point.Lng > 180 {
				return domain.ErrValidation("koordinat polygon geofence di luar rentang yang sah").
					WithDetail("polygon_index", index)
			}
		}
	}
	return nil
}
