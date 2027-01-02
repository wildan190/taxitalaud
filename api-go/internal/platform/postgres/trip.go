package postgres

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// TripRepository menyimpan perjalanan pada PostgreSQL.
type TripRepository struct {
	db *sql.DB
}

// NewTripRepository membuat penyimpanan perjalanan baru.
func NewTripRepository(db *sql.DB) *TripRepository {
	return &TripRepository{db: db}
}

var _ domain.TripRepository = (*TripRepository)(nil)

// activeTripStatuses adalah klausa status trip yang masih berjalan.
const activeTripStatuses = `'{"REQUESTED","DRIVER_ASSIGNED","DRIVER_ARRIVING","IN_PROGRESS"}'::text[]`

// tripSelect memuat semua kolom trip beserta nama penumpang, driver, dan plat kendaraan.
const tripSelect = `
SELECT t.id::text, t.passenger_id::text, pu.full_name,
       COALESCE(t.driver_id::text, ''), COALESCE(du.full_name, ''), COALESCE(du.phone, ''),
       COALESCE(d.vehicle_plate, ''), t.status, t.vehicle_type,
       t.pickup_lat, t.pickup_lng, t.pickup_address,
       t.dropoff_lat, t.dropoff_lng, t.dropoff_address,
       t.distance_km::float8, t.duration_min::float8, t.fare_idr, t.pricing_snapshot,
       t.cancel_reason, COALESCE(t.cancelled_by::text, ''),
       t.requested_at, t.assigned_at, t.arriving_at, t.started_at, t.completed_at, t.cancelled_at,
       t.created_at, t.updated_at,
       r.score, COALESCE(r.comment, ''), t.payment_method,
       t.payment_order_id, t.payment_token, t.payment_status,
       t.payment_channel, t.payment_number, t.payment_biller_code, t.payment_qr_url, t.payment_expires_at,
       t.voucher_code, t.discount_idr,
       t.cargo_description, t.cargo_recipient_name, t.cargo_recipient_phone, t.boat_type,
       t.points_earned, t.points_redeemed, t.points_discount_idr, t.driver_fare_idr
FROM trips t
JOIN users pu ON pu.id = t.passenger_id
LEFT JOIN users du ON du.id = t.driver_id
LEFT JOIN drivers d ON d.user_id = t.driver_id
LEFT JOIN trip_ratings r ON r.trip_id = t.id`

// scanTrip memetakan satu baris tripSelect menjadi entitas domain.
func scanTrip(row interface{ Scan(dest ...any) error }) (*domain.Trip, error) {
	var (
		trip           domain.Trip
		snapshot       []byte
		assigned       sql.NullTime
		arriving       sql.NullTime
		started        sql.NullTime
		completed      sql.NullTime
		cancelled      sql.NullTime
		paymentExpires sql.NullTime
		ratingScore    sql.NullInt64
	)
	if err := row.Scan(
		&trip.ID, &trip.PassengerID, &trip.PassengerName,
		&trip.DriverID, &trip.DriverName, &trip.DriverPhone,
		&trip.DriverPlate, &trip.Status, &trip.VehicleType,
		&trip.Pickup.Lat, &trip.Pickup.Lng, &trip.PickupAddress,
		&trip.Dropoff.Lat, &trip.Dropoff.Lng, &trip.DropoffAddress,
		&trip.DistanceKM, &trip.DurationMin, &trip.FareIDR, &snapshot,
		&trip.CancelReason, &trip.CancelledBy,
		&trip.RequestedAt, &assigned, &arriving, &started, &completed, &cancelled,
		&trip.CreatedAt, &trip.UpdatedAt,
		&ratingScore, &trip.RatingComment, &trip.PaymentMethod,
		&trip.PaymentOrderID, &trip.PaymentToken, &trip.PaymentStatus,
		&trip.PaymentChannel, &trip.PaymentNumber, &trip.PaymentBillerCode, &trip.PaymentQRURL, &paymentExpires,
		&trip.VoucherCode, &trip.DiscountIDR,
		&trip.CargoDescription, &trip.CargoRecipientName, &trip.CargoRecipientPhone, &trip.BoatType,
		&trip.PointsEarned, &trip.PointsRedeemed, &trip.PointsDiscountIDR, &trip.DriverFareIDR,
	); err != nil {
		return nil, err
	}
	trip.AssignedAt = nullTimePtr(assigned)
	trip.ArrivingAt = nullTimePtr(arriving)
	trip.StartedAt = nullTimePtr(started)
	trip.CompletedAt = nullTimePtr(completed)
	trip.CancelledAt = nullTimePtr(cancelled)
	trip.PaymentExpiresAt = nullTimePtr(paymentExpires)
	if ratingScore.Valid {
		score := int(ratingScore.Int64)
		trip.RatingScore = &score
	}
	if len(snapshot) > 0 {
		if err := json.Unmarshal(snapshot, &trip.Quote); err != nil {
			return nil, fmt.Errorf("urai pricing snapshot: %w", err)
		}
	}
	return &trip, nil
}

// tripStatusStrings mengubah daftar status trip menjadi string.
func tripStatusStrings(statuses []domain.TripStatus) []string {
	out := make([]string, 0, len(statuses))
	for _, status := range statuses {
		out = append(out, string(status))
	}
	return out
}

// isUniqueViolation melaporkan apakah error adalah pelanggaran batasan unik.
// Bila constraintName diisi, hanya pelanggaran pada batasan itu yang cocok.
func isUniqueViolation(err error, constraintName string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	return constraintName == "" || pgErr.ConstraintName == constraintName
}
