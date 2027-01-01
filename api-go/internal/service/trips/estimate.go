package trips

import (
	"context"
	"math"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Estimate menghitung jarak, durasi, dan tarif untuk seluruh jenis layanan.
func (s *Service) Estimate(ctx context.Context, pickup, dropoff domain.GeoPoint, vehicle domain.VehicleType) (EstimateResult, error) {
	if err := s.geofence.EnsureInside(ctx, pickup, dropoff); err != nil {
		return EstimateResult{}, err
	}
	pricings, err := s.pricing.List(ctx, true)
	if err != nil {
		return EstimateResult{}, err
	}
	if len(pricings) == 0 {
		return EstimateResult{}, domain.ErrNotFound("konfigurasi tarif")
	}

	metrics := s.rideRoute(ctx, pickup, dropoff)
	distance, duration := metrics.DistanceKM, metrics.DurationMin
	options := make([]domain.Quote, 0, len(pricings))
	var chosen *domain.Quote
	for index := range pricings {
		quote := pricings[index].QuoteFromDistance(distance, duration)
		options = append(options, quote)
		if pricings[index].VehicleType == vehicle {
			selected := quote
			chosen = &selected
		}
	}
	if chosen == nil {
		return EstimateResult{}, domain.ErrNotFound("tarif untuk jenis kendaraan tersebut")
	}
	settings, err := s.payments.Get(ctx)
	if err != nil {
		return EstimateResult{}, err
	}
	return EstimateResult{
		Quote: *chosen, Options: options,
		PaymentMethods: settings.Methods(), AverageSpeedKMH: s.opts.AverageSpeedKMH,
		Geometry: metrics.Geometry,
	}, nil
}

// rideRoute menghitung metrik rute lengkap (jarak, durasi, geometri).
// Bila layanan perutean (mis. OSRM) tersedia dan berhasil, nilainya dipakai;
// jika tidak dikonfigurasi atau gagal, jatuh ke perkiraan garis lurus
// (haversine) dikalikan road factor dengan geometri kosong.
func (s *Service) rideRoute(ctx context.Context, from, to domain.GeoPoint) domain.RouteMetrics {
	if s.router != nil {
		if metrics, err := s.router.Route(ctx, from, to); err == nil {
			if metrics.Geometry == nil {
				metrics.Geometry = []domain.GeoPoint{}
			}
			return metrics
		}
	}
	distance := math.Round(domain.HaversineKM(from, to)*s.opts.RoadFactor*1000) / 1000
	duration := domain.EstimatedRideMinutes(distance, s.opts.AverageSpeedKMH)
	return domain.RouteMetrics{DistanceKM: distance, DurationMin: duration, Geometry: []domain.GeoPoint{}}
}

// rideMetrics menghitung perkiraan jarak tempuh (km) dan durasi (menit).
// Nilainya diambil dari rideRoute; geometri tidak dipakai di sini.
func (s *Service) rideMetrics(ctx context.Context, from, to domain.GeoPoint) (float64, float64) {
	metrics := s.rideRoute(ctx, from, to)
	return metrics.DistanceKM, metrics.DurationMin
}

// RouteBetween menghitung rute berkendara antara dua titik sembarang. Dipakai
// untuk navigasi (mis. garis rute driver menuju titik jemput/tujuan berikutnya).
func (s *Service) RouteBetween(ctx context.Context, from, to domain.GeoPoint) (domain.RouteMetrics, error) {
	if !from.Valid() || !to.Valid() {
		return domain.RouteMetrics{}, domain.ErrValidation("titik rute tidak valid")
	}
	return s.rideRoute(ctx, from, to), nil
}
