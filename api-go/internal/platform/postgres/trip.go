package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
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
       t.payment_order_id, t.payment_token, t.payment_status
FROM trips t
JOIN users pu ON pu.id = t.passenger_id
LEFT JOIN users du ON du.id = t.driver_id
LEFT JOIN drivers d ON d.user_id = t.driver_id
LEFT JOIN trip_ratings r ON r.trip_id = t.id`

// scanTrip memetakan satu baris tripSelect menjadi entitas domain.
func scanTrip(row interface{ Scan(dest ...any) error }) (*domain.Trip, error) {
	var (
		trip        domain.Trip
		snapshot    []byte
		assigned    sql.NullTime
		arriving    sql.NullTime
		started     sql.NullTime
		completed   sql.NullTime
		cancelled   sql.NullTime
		ratingScore sql.NullInt64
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
	); err != nil {
		return nil, err
	}
	trip.AssignedAt = nullTimePtr(assigned)
	trip.ArrivingAt = nullTimePtr(arriving)
	trip.StartedAt = nullTimePtr(started)
	trip.CompletedAt = nullTimePtr(completed)
	trip.CancelledAt = nullTimePtr(cancelled)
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

// Create menyimpan perjalanan baru memakai UUID yang dibuat di sisi Go.
func (r *TripRepository) Create(ctx context.Context, t *domain.Trip) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	snapshot, err := json.Marshal(t.Quote)
	if err != nil {
		return fmt.Errorf("urai pricing snapshot: %w", err)
	}
	requestedAt := t.RequestedAt
	if requestedAt.IsZero() {
		requestedAt = time.Now()
	}

	const query = `
		INSERT INTO trips (
			id, passenger_id, driver_id, status, vehicle_type,
			pickup_lat, pickup_lng, pickup_address, pickup_geog,
			dropoff_lat, dropoff_lng, dropoff_address, dropoff_geog,
			distance_km, duration_min, fare_idr, pricing_snapshot, payment_method,
			cancel_reason, cancelled_by,
			requested_at, assigned_at, arriving_at, started_at, completed_at, cancelled_at
		) VALUES (
			$1::uuid, $2::uuid, NULLIF($3, '')::uuid, $4, $5,
			$6, $7, $8, ST_SetSRID(ST_MakePoint($7, $6), 4326)::geography,
			$9, $10, $11, ST_SetSRID(ST_MakePoint($10, $9), 4326)::geography,
			$12, $13, $14, $15::jsonb, $16,
			$17, NULLIF($18, '')::uuid,
			$19, $20, $21, $22, $23, $24
		)
		RETURNING created_at, updated_at`

	if err := r.db.QueryRowContext(ctx, query,
		t.ID, t.PassengerID, t.DriverID, string(t.Status), string(t.VehicleType),
		t.Pickup.Lat, t.Pickup.Lng, t.PickupAddress,
		t.Dropoff.Lat, t.Dropoff.Lng, t.DropoffAddress,
		t.DistanceKM, t.DurationMin, t.FareIDR, string(snapshot), string(t.PaymentMethod),
		t.CancelReason, t.CancelledBy,
		requestedAt, t.AssignedAt, t.ArrivingAt, t.StartedAt, t.CompletedAt, t.CancelledAt,
	).Scan(&t.CreatedAt, &t.UpdatedAt); err != nil {
		// Dua request pemesanan paralel dari penumpang yang sama tiba di sini
		// bersamaan; index unik parsial menolak yang kedua agar hanya ada satu
		// perjalanan aktif. Ubah menjadi 409 yang ramah, bukan 500.
		if isUniqueViolation(err, "trips_active_passenger_uniq") {
			return domain.ErrConflict(domain.CodeConflict, "masih ada perjalanan aktif")
		}
		return fmt.Errorf("simpan trip: %w", err)
	}
	t.RequestedAt = requestedAt
	return nil
}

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

// AttachDriver memasangkan driver ke trip hanya bila trip masih berstatus expected.
func (r *TripRepository) AttachDriver(ctx context.Context, tripID, driverID string, at time.Time, expected domain.TripStatus) error {
	const query = `
		UPDATE trips
		SET driver_id = $2::uuid, status = 'DRIVER_ASSIGNED', assigned_at = $3, updated_at = now()
		WHERE id = $1::uuid AND status = $4 AND driver_id IS NULL`
	result, err := r.db.ExecContext(ctx, query, tripID, driverID, at, string(expected))
	if err != nil {
		// Driver yang masih memegang perjalanan aktif ditolak oleh index unik
		// parsial; ini penjaga terakhir agar satu driver hanya bisa memegang
		// satu perjalanan aktif meski dua permintaan datang bersamaan.
		if isUniqueViolation(err, "trips_active_driver_uniq") {
			return domain.ErrConflict(domain.CodeConflict, "driver masih memiliki perjalanan aktif")
		}
		return fmt.Errorf("pasang driver ke trip: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrConflict("", "order sudah diambil driver lain")
	}
	return nil
}

// UpdateStatus mengubah status trip hanya bila status saat ini sama dengan expected.
func (r *TripRepository) UpdateStatus(ctx context.Context, t *domain.Trip, expected domain.TripStatus) error {
	const query = `
		UPDATE trips
		SET status       = $2,
		    cancel_reason = $3,
		    cancelled_by = NULLIF($4, '')::uuid,
		    assigned_at  = COALESCE(assigned_at, $5),
		    arriving_at  = COALESCE(arriving_at, $6),
		    started_at   = COALESCE(started_at, $7),
		    completed_at = COALESCE(completed_at, $8),
		    cancelled_at = COALESCE(cancelled_at, $9),
		    updated_at   = now()
		WHERE id = $1::uuid AND status = $10`
	result, err := r.db.ExecContext(ctx, query,
		t.ID, string(t.Status), t.CancelReason, t.CancelledBy,
		t.AssignedAt, t.ArrivingAt, t.StartedAt, t.CompletedAt, t.CancelledAt,
		string(expected))
	if err != nil {
		return fmt.Errorf("ubah status trip: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrInvalidTransition(string(expected), string(t.Status))
	}
	return nil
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

// AddEvent mencatat satu transisi status trip untuk audit dan replay.
func (r *TripRepository) AddEvent(ctx context.Context, e *domain.TripEvent) error {
	const query = `
		INSERT INTO trip_events (trip_id, actor_id, actor_role, from_status, to_status, payload)
		VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4, $5, $6::jsonb)
		RETURNING id, created_at`
	if err := r.db.QueryRowContext(ctx, query,
		e.TripID, e.ActorID, e.ActorRole, string(e.FromStatus), string(e.ToStatus), jsonMapOrEmpty(e.Payload),
	).Scan(&e.ID, &e.CreatedAt); err != nil {
		return fmt.Errorf("simpan event trip: %w", err)
	}
	return nil
}

// Events mengambil riwayat transisi status sebuah trip.
func (r *TripRepository) Events(ctx context.Context, tripID string) ([]domain.TripEvent, error) {
	const query = `
		SELECT id, trip_id::text, COALESCE(actor_id::text, ''), actor_role, from_status, to_status, payload, created_at
		FROM trip_events
		WHERE trip_id = $1::uuid
		ORDER BY created_at, id`
	rows, err := r.db.QueryContext(ctx, query, tripID)
	if err != nil {
		return nil, fmt.Errorf("daftar event trip: %w", err)
	}
	defer func() { _ = rows.Close() }()

	events := make([]domain.TripEvent, 0)
	for rows.Next() {
		var (
			event   domain.TripEvent
			payload []byte
		)
		if err := rows.Scan(
			&event.ID, &event.TripID, &event.ActorID, &event.ActorRole,
			&event.FromStatus, &event.ToStatus, &payload, &event.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("baca event trip: %w", err)
		}
		if len(payload) > 0 {
			if err := json.Unmarshal(payload, &event.Payload); err != nil {
				return nil, fmt.Errorf("urai payload event: %w", err)
			}
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi event trip: %w", err)
	}
	return events, nil
}

// Earnings merekap pendapatan driver pada satu hari.
func (r *TripRepository) Earnings(ctx context.Context, driverID string, day time.Time) (domain.DriverEarnings, error) {
	query := tripSelect + ` WHERE t.driver_id = $1::uuid
		AND t.created_at >= $2 AND t.created_at < $2 + interval '1 day'
		ORDER BY t.created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, driverID, day)
	if err != nil {
		return domain.DriverEarnings{}, fmt.Errorf("daftar trip pendapatan: %w", err)
	}
	defer func() { _ = rows.Close() }()

	earnings := domain.DriverEarnings{Date: day, Items: make([]domain.Trip, 0)}
	for rows.Next() {
		trip, err := scanTrip(rows)
		if err != nil {
			return domain.DriverEarnings{}, fmt.Errorf("baca trip pendapatan: %w", err)
		}
		earnings.Items = append(earnings.Items, *trip)
		earnings.TotalTrips++
		switch trip.Status {
		case domain.TripCompleted:
			earnings.CompletedTrips++
			earnings.TotalFareIDR += trip.FareIDR
		case domain.TripCancelled:
			earnings.CancelledTrips++
		}
	}
	if err := rows.Err(); err != nil {
		return domain.DriverEarnings{}, fmt.Errorf("iterasi trip pendapatan: %w", err)
	}
	return earnings, nil
}

// AddRating menyimpan penilaian penumpang lalu menghitung ulang rata-rata
// rating driver. Keduanya dijalankan dalam satu transaksi agar rata-rata
// selalu mencerminkan penilaian yang baru saja masuk.
func (r *TripRepository) AddRating(ctx context.Context, rating *domain.TripRating) (*domain.DriverRating, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi penilaian: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	const insertQuery = `
		INSERT INTO trip_ratings (trip_id, passenger_id, driver_id, score, comment)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5)
		RETURNING id::text, created_at`
	if err := tx.QueryRowContext(ctx, insertQuery,
		rating.TripID, rating.PassengerID, rating.DriverID, rating.Score, rating.Comment,
	).Scan(&rating.ID, &rating.CreatedAt); err != nil {
		if isUniqueViolation(err, "trip_ratings_trip_uniq") {
			return nil, domain.ErrConflict(domain.CodeConflict, "perjalanan ini sudah dinilai")
		}
		return nil, fmt.Errorf("simpan penilaian: %w", err)
	}

	const recomputeQuery = `
		UPDATE drivers d
		SET rating       = agg.average,
		    rating_count = agg.total,
		    updated_at   = now()
		FROM (
			SELECT driver_id, ROUND(AVG(score)::numeric, 2)::float8 AS average, COUNT(*)::int AS total
			FROM trip_ratings
			WHERE driver_id = $1::uuid
			GROUP BY driver_id
		) agg
		WHERE d.user_id = agg.driver_id
		RETURNING d.rating::float8, d.rating_count`
	aggregate := domain.DriverRating{DriverID: rating.DriverID}
	if err := tx.QueryRowContext(ctx, recomputeQuery, rating.DriverID).
		Scan(&aggregate.Rating, &aggregate.Count); err != nil {
		return nil, fmt.Errorf("hitung ulang rating driver: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("simpan penilaian: %w", err)
	}
	return &aggregate, nil
}

// SavePaymentIntent menyimpan order_id dan token Snap pada trip lalu menandai
// pembayarannya menunggu penyelesaian.
func (r *TripRepository) SavePaymentIntent(ctx context.Context, tripID, orderID, token string) error {
	const query = `
		UPDATE trips
		SET payment_order_id = $2,
		    payment_token    = $3,
		    payment_status   = 'PENDING',
		    updated_at       = now()
		WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, tripID, orderID, token); err != nil {
		return fmt.Errorf("simpan transaksi pembayaran trip: %w", err)
	}
	return nil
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

// SetPaymentStatus menetapkan status pembayaran sebuah trip.
func (r *TripRepository) SetPaymentStatus(ctx context.Context, tripID string, status domain.PaymentStatus) error {
	const query = `
		UPDATE trips
		SET payment_status = $2,
		    updated_at     = now()
		WHERE id = $1::uuid`
	result, err := r.db.ExecContext(ctx, query, tripID, string(status))
	if err != nil {
		return fmt.Errorf("ubah status pembayaran trip: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound("trip")
	}
	return nil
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
