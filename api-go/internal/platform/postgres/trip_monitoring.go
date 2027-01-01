package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ActivePoints mengambil proyeksi ringkas trip aktif untuk peta monitoring.
// Bila island diisi, hanya trip yang titik jemputnya berada dalam radius 15 km
// dari minimal satu POI pada pulau tersebut yang dikembalikan. Sama seperti
// filter island pada List: ini heuristik berbasis sebaran POI, TODO ganti
// dengan uji titik-dalam-polygon batas pulau resmi bila datanya tersedia.
func (r *TripRepository) ActivePoints(ctx context.Context, island string) ([]domain.ActiveTripPoint, error) {
	query := `
		SELECT t.id::text, t.status, t.vehicle_type, pu.full_name,
		       COALESCE(du.full_name, ''), COALESCE(du.phone, ''),
		       d.last_lat, d.last_lng,
		       t.pickup_lat, t.pickup_lng, t.dropoff_lat, t.dropoff_lng,
		       t.fare_idr, t.updated_at
		FROM trips t
		JOIN users pu ON pu.id = t.passenger_id
		LEFT JOIN users du ON du.id = t.driver_id
		LEFT JOIN drivers d ON d.user_id = t.driver_id
		WHERE t.status = ANY(` + activeTripStatuses + `)`

	args := make([]any, 0, 1)
	if island != "" {
		args = append(args, island)
		query += fmt.Sprintf(`
		AND EXISTS (
			SELECT 1 FROM pois p
			WHERE p.island = $%d AND ST_DWithin(t.pickup_geog, p.location, 15000)
		)`, len(args))
	}
	query += `
		ORDER BY t.updated_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("daftar titik trip aktif: %w", err)
	}
	defer func() { _ = rows.Close() }()

	points := make([]domain.ActiveTripPoint, 0)
	for rows.Next() {
		var (
			point   domain.ActiveTripPoint
			lastLat sql.NullFloat64
			lastLng sql.NullFloat64
		)
		if err := rows.Scan(
			&point.TripID, &point.Status, &point.VehicleType, &point.PassengerName,
			&point.DriverName, &point.DriverPhone,
			&lastLat, &lastLng,
			&point.Pickup.Lat, &point.Pickup.Lng, &point.Dropoff.Lat, &point.Dropoff.Lng,
			&point.FareIDR, &point.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("baca titik trip aktif: %w", err)
		}
		if lastLat.Valid && lastLng.Valid && !(lastLat.Float64 == 0 && lastLng.Float64 == 0) {
			point.DriverPoint = &domain.GeoPoint{Lat: lastLat.Float64, Lng: lastLng.Float64}
		}
		points = append(points, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi titik trip aktif: %w", err)
	}
	return points, nil
}

// Stats menghitung KPI dashboard admin dalam satu kueri agregat.
func (r *TripRepository) Stats(ctx context.Context, day time.Time) (domain.TripStats, error) {
	const query = `
		SELECT
			(SELECT COUNT(*) FROM trips WHERE created_at >= $1 AND created_at < $1 + interval '1 day'),
			(SELECT COUNT(*) FROM trips WHERE status = ANY(` + activeTripStatuses + `)),
			(SELECT COUNT(*) FROM drivers WHERE is_online),
			(SELECT COUNT(*) FROM trips WHERE status = 'COMPLETED' AND completed_at >= $1 AND completed_at < $1 + interval '1 day'),
			(SELECT COUNT(*) FROM trips WHERE status = 'CANCELLED' AND cancelled_at >= $1 AND cancelled_at < $1 + interval '1 day'),
			(SELECT COALESCE(SUM(fare_idr), 0)::bigint FROM trips WHERE status = 'COMPLETED' AND completed_at >= $1 AND completed_at < $1 + interval '1 day')`

	var stats domain.TripStats
	if err := r.db.QueryRowContext(ctx, query, day).Scan(
		&stats.TripsToday, &stats.ActiveTrips, &stats.DriversOnline,
		&stats.CompletedToday, &stats.CancelledToday, &stats.RevenueToday,
	); err != nil {
		return domain.TripStats{}, fmt.Errorf("statistik trip: %w", err)
	}

	denominator := stats.CompletedToday + stats.CancelledToday
	if denominator > 0 {
		stats.CompletionRate = math.Round(float64(stats.CompletedToday)/float64(denominator)*100) / 100
	}
	return stats, nil
}
