package admin

import (
	"context"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Stats menghitung KPI dashboard untuk hari berjalan.
func (s *Service) Stats(ctx context.Context) (domain.TripStats, error) {
	now := s.clock.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return s.trips.Stats(ctx, day)
}

// Monitoring mengambil titik trip aktif untuk peta monitoring admin.
// island opsional menyaring berdasarkan pulau titik jemput.
func (s *Service) Monitoring(ctx context.Context, island string) ([]domain.ActiveTripPoint, error) {
	return s.trips.ActivePoints(ctx, island)
}

// Trips mengambil daftar trip dengan saringan lengkap.
func (s *Service) Trips(ctx context.Context, f domain.TripFilter) ([]domain.Trip, int, error) {
	return s.trips.List(ctx, f)
}

// Audit mengambil riwayat catatan audit.
func (s *Service) Audit(ctx context.Context, entity, entityID string, limit, offset int) ([]domain.AuditEntry, int, error) {
	return s.audit.List(ctx, entity, entityID, limit, offset)
}
