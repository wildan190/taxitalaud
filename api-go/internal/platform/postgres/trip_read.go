package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ByID mengambil perjalanan berdasarkan id.
func (r *TripRepository) ByID(ctx context.Context, id string) (*domain.Trip, error) {
	query := tripSelect + ` WHERE t.id = $1::uuid`
	trip, err := scanTrip(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("trip")
	}
	if err != nil {
		return nil, fmt.Errorf("baca trip: %w", err)
	}
	return trip, nil
}

// ActiveByPassenger mengambil trip aktif milik satu penumpang.
func (r *TripRepository) ActiveByPassenger(ctx context.Context, passengerID string) (*domain.Trip, error) {
	query := tripSelect + ` WHERE t.passenger_id = $1::uuid AND t.status = ANY(` + activeTripStatuses + `)
		ORDER BY t.created_at DESC LIMIT 1`
	trip, err := scanTrip(r.db.QueryRowContext(ctx, query, passengerID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("trip aktif")
	}
	if err != nil {
		return nil, fmt.Errorf("baca trip aktif penumpang: %w", err)
	}
	return trip, nil
}

// ActiveByDriver mengambil trip aktif milik satu driver.
func (r *TripRepository) ActiveByDriver(ctx context.Context, driverID string) (*domain.Trip, error) {
	query := tripSelect + ` WHERE t.driver_id = $1::uuid AND t.status = ANY(` + activeTripStatuses + `)
		ORDER BY t.created_at DESC LIMIT 1`
	trip, err := scanTrip(r.db.QueryRowContext(ctx, query, driverID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("trip aktif")
	}
	if err != nil {
		return nil, fmt.Errorf("baca trip aktif driver: %w", err)
	}
	return trip, nil
}

// List mengambil daftar trip beserta total baris yang cocok.
func (r *TripRepository) List(ctx context.Context, f domain.TripFilter) ([]domain.Trip, int, error) {
	conditions := []string{"TRUE"}
	args := make([]any, 0, 6)

	if len(f.Status) > 0 {
		args = append(args, pgArray(tripStatusStrings(f.Status)))
		conditions = append(conditions, fmt.Sprintf("t.status = ANY($%d::text[])", len(args)))
	}
	if f.VehicleType != nil {
		args = append(args, string(*f.VehicleType))
		conditions = append(conditions, fmt.Sprintf("t.vehicle_type = $%d", len(args)))
	}
	if f.PassengerID != "" {
		args = append(args, f.PassengerID)
		conditions = append(conditions, fmt.Sprintf("t.passenger_id = $%d::uuid", len(args)))
	}
	if f.DriverID != "" {
		args = append(args, f.DriverID)
		conditions = append(conditions, fmt.Sprintf("t.driver_id = $%d::uuid", len(args)))
	}
	if f.Island != "" {
		args = append(args, f.Island)
		// Heuristik penyaringan pulau: sebuah trip dianggap berada di pulau
		// tertentu bila titik jemputnya (pickup_geog) berada dalam radius 15 km
		// dari minimal satu POI yang kolom island-nya sama. Pendekatan ini
		// berbasis sebaran POI, bukan batas pulau resmi.
		// TODO: ganti dengan uji titik-dalam-polygon batas pulau resmi bila data
		// polygon per pulau sudah tersedia.
		conditions = append(conditions, fmt.Sprintf(
			"EXISTS (SELECT 1 FROM pois p WHERE p.island = $%d AND ST_DWithin(t.pickup_geog, p.location, 15000))",
			len(args)))
	}
	if f.From != nil {
		args = append(args, *f.From)
		conditions = append(conditions, fmt.Sprintf("t.created_at >= $%d", len(args)))
	}
	if f.To != nil {
		args = append(args, *f.To)
		conditions = append(conditions, fmt.Sprintf("t.created_at <= $%d", len(args)))
	}
	where := " WHERE " + strings.Join(conditions, " AND ")

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM trips t`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung trip: %w", err)
	}

	listQuery := tripSelect + where +
		fmt.Sprintf(" ORDER BY t.created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	listArgs := append(append([]any{}, args...), f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar trip: %w", err)
	}
	defer func() { _ = rows.Close() }()

	trips := make([]domain.Trip, 0)
	for rows.Next() {
		trip, err := scanTrip(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("baca trip: %w", err)
		}
		trips = append(trips, *trip)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi trip: %w", err)
	}
	return trips, total, nil
}

// ByPaymentOrderID mengambil trip berdasarkan order_id Midtrans. Dipakai untuk
// mencocokkan notifikasi webhook dengan perjalanannya.
func (r *TripRepository) ByPaymentOrderID(ctx context.Context, orderID string) (*domain.Trip, error) {
	query := tripSelect + ` WHERE t.payment_order_id = $1`
	trip, err := scanTrip(r.db.QueryRowContext(ctx, query, orderID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("transaksi pembayaran")
	}
	if err != nil {
		return nil, fmt.Errorf("baca trip berdasarkan order_id: %w", err)
	}
	return trip, nil
}
