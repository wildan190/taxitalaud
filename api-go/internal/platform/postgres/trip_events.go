package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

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
			// Driver menerima tarif penuh (driver_fare_idr). Potongan poin
			// hanya mengurangi yang dibayar penumpang. Untuk trip lama yang
			// belum memiliki driver_fare_idr, pakai fare_idr.
			payout := trip.DriverFareIDR
			if payout <= 0 {
				payout = trip.FareIDR
			}
			earnings.TotalFareIDR += payout
		case domain.TripCancelled:
			earnings.CancelledTrips++
		}
	}
	if err := rows.Err(); err != nil {
		return domain.DriverEarnings{}, fmt.Errorf("iterasi trip pendapatan: %w", err)
	}
	return earnings, nil
}
