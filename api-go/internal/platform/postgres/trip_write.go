package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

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
			requested_at, assigned_at, arriving_at, started_at, completed_at, cancelled_at,
			voucher_code, discount_idr,
			cargo_description, cargo_recipient_name, cargo_recipient_phone, boat_type,
			points_earned, points_redeemed, points_discount_idr, driver_fare_idr
		) VALUES (
			$1::uuid, $2::uuid, NULLIF($3, '')::uuid, $4, $5,
			$6, $7, $8, ST_SetSRID(ST_MakePoint($7, $6), 4326)::geography,
			$9, $10, $11, ST_SetSRID(ST_MakePoint($10, $9), 4326)::geography,
			$12, $13, $14, $15::jsonb, $16,
			$17, NULLIF($18, '')::uuid,
			$19, $20, $21, $22, $23, $24, $25, $26,
			$27, $28, $29, $30, $31, $32, $33, $34
		)
		RETURNING created_at, updated_at`

	if err := r.db.QueryRowContext(ctx, query,
		t.ID, t.PassengerID, t.DriverID, string(t.Status), string(t.VehicleType),
		t.Pickup.Lat, t.Pickup.Lng, t.PickupAddress,
		t.Dropoff.Lat, t.Dropoff.Lng, t.DropoffAddress,
		t.DistanceKM, t.DurationMin, t.FareIDR, string(snapshot), string(t.PaymentMethod),
		t.CancelReason, t.CancelledBy,
		requestedAt, t.AssignedAt, t.ArrivingAt, t.StartedAt, t.CompletedAt, t.CancelledAt,
		t.VoucherCode, t.DiscountIDR,
		t.CargoDescription, t.CargoRecipientName, t.CargoRecipientPhone, t.BoatType,
		t.PointsEarned, t.PointsRedeemed, t.PointsDiscountIDR, t.DriverFareIDR,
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
		    points_earned = $11,
		    updated_at   = now()
		WHERE id = $1::uuid AND status = $10`
	result, err := r.db.ExecContext(ctx, query,
		t.ID, string(t.Status), t.CancelReason, t.CancelledBy,
		t.AssignedAt, t.ArrivingAt, t.StartedAt, t.CompletedAt, t.CancelledAt,
		string(expected), t.PointsEarned)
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

// SavePaymentIntent menyimpan order_id, token Snap, dan rincian instruksi
// pembayaran (kanal, nomor VA/bill, tautan QR) pada trip lalu menandai
// pembayarannya menunggu penyelesaian.
func (r *TripRepository) SavePaymentIntent(ctx context.Context, tripID, orderID, token string, charge domain.PaymentCharge) error {
	const query = `
		UPDATE trips
		SET payment_order_id   = $2,
		    payment_token      = $3,
		    payment_channel    = $4,
		    payment_number     = $5,
		    payment_biller_code = $6,
		    payment_qr_url     = $7,
		    payment_expires_at = $8,
		    payment_status     = 'PENDING',
		    updated_at         = now()
		WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query,
		tripID, orderID, token, string(charge.Channel),
		charge.Number, charge.BillerCode, charge.QRURL, charge.ExpiresAt,
	); err != nil {
		return fmt.Errorf("simpan transaksi pembayaran trip: %w", err)
	}
	return nil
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
