package trips

import (
	"context"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ByID mengambil trip dengan memeriksa hak akses pemanggil.
func (s *Service) ByID(ctx context.Context, tripID string, actor Actor) (*domain.Trip, error) {
	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return nil, err
	}
	if !canView(trip, actor) {
		return nil, domain.ErrForbidden("tidak berhak melihat perjalanan ini")
	}
	return trip, nil
}

// TripRoute menghitung ulang rute sebuah trip (jarak, durasi, dan geometri)
// dengan memakai pemeriksaan hak akses yang sama seperti ByID: penumpang
// pemilik, driver yang ditugaskan, atau admin. Bila perutean tidak tersedia
// atau gagal, dikembalikan perkiraan haversine dengan geometri kosong.
func (s *Service) TripRoute(ctx context.Context, tripID string, actor Actor) (domain.RouteMetrics, error) {
	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return domain.RouteMetrics{}, err
	}
	if !canView(trip, actor) {
		return domain.RouteMetrics{}, domain.ErrForbidden("tidak berhak melihat rute perjalanan ini")
	}
	return s.rideRoute(ctx, trip.Pickup, trip.Dropoff), nil
}

// History mengambil riwayat perjalanan milik satu penumpang.
func (s *Service) History(ctx context.Context, passengerID string, limit, offset int) ([]domain.Trip, int, error) {
	return s.trips.List(ctx, domain.TripFilter{
		PassengerID: passengerID,
		Limit:       limit,
		Offset:      offset,
	})
}

// DriverHistory mengambil riwayat perjalanan yang pernah ditangani seorang driver.
func (s *Service) DriverHistory(ctx context.Context, driverID string, limit, offset int) ([]domain.Trip, int, error) {
	return s.trips.List(ctx, domain.TripFilter{
		DriverID: driverID,
		Limit:    limit,
		Offset:   offset,
	})
}

// Cancel membatalkan trip oleh penumpang, driver terkait, atau admin.
func (s *Service) Cancel(ctx context.Context, tripID string, actor Actor, reason string) (*domain.Trip, error) {
	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return nil, err
	}
	if !trip.Status.IsActive() {
		return nil, domain.ErrInvalidTransition(string(trip.Status), string(domain.TripCancelled))
	}
	if !canControl(trip, actor) {
		return nil, domain.ErrForbidden("tidak berhak membatalkan perjalanan ini")
	}
	return s.transition(ctx, trip, actor, domain.TripCancelled, reason)
}

// UpdateStatus memajukan status trip oleh driver yang ditugaskan.
func (s *Service) UpdateStatus(ctx context.Context, tripID, driverID string, next domain.TripStatus, note string) (*domain.Trip, error) {
	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return nil, err
	}
	if trip.DriverID != driverID {
		return nil, domain.ErrForbidden("hanya driver yang ditugaskan dapat mengubah status perjalanan")
	}
	switch next {
	case domain.TripDriverArriving, domain.TripInProgress, domain.TripCompleted, domain.TripCancelled:
	default:
		return nil, domain.ErrValidation("status tujuan tidak diizinkan untuk driver")
	}
	return s.transition(ctx, trip, Actor{ID: driverID, Role: domain.RoleDriver}, next, note)
}

// transition menjalankan perpindahan status yang tervalidasi.
func (s *Service) transition(ctx context.Context, trip *domain.Trip, actor Actor, next domain.TripStatus, reason string) (*domain.Trip, error) {
	current := trip.Status
	if !current.CanTransitionTo(next) {
		return nil, domain.ErrInvalidTransition(string(current), string(next))
	}

	now := s.clock.Now()
	trip.Status = next
	switch next {
	case domain.TripDriverArriving:
		trip.ArrivingAt = &now
	case domain.TripInProgress:
		trip.StartedAt = &now
	case domain.TripCompleted:
		trip.CompletedAt = &now
		// Poin bonus dihitung saat perjalanan selesai: 10 poin per kelipatan
		// Rp10.000 tarif yang dibayar penumpang.
		trip.PointsEarned = domain.EarnedPoints(trip.FareIDR)
	case domain.TripCancelled:
		trip.CancelledAt = &now
		trip.CancelReason = reason
		trip.CancelledBy = actor.ID
	}

	if err := s.trips.UpdateStatus(ctx, trip, current); err != nil {
		return nil, err
	}

	payload := map[string]any{"status": string(next)}
	if reason != "" {
		payload["reason"] = reason
	}
	_ = s.trips.AddEvent(ctx, &domain.TripEvent{
		TripID:     trip.ID,
		ActorID:    actor.ID,
		ActorRole:  string(actor.Role),
		FromStatus: current,
		ToStatus:   next,
		Payload:    payload,
	})

	if next == domain.TripCompleted {
		if trip.DriverID != "" {
			_ = s.drivers.IncrementTrips(ctx, trip.DriverID)
		}
		// Kreditkan poin ke saldo penumpang. Bersifat best-effort: status trip
		// sudah tersimpan, jadi kegagalan di sini tidak membatalkan perjalanan.
		s.awardPoints(ctx, trip)
	}

	// Perjalanan berbayar saldo dompet dikembalikan penuh saat dibatalkan,
	// karena saldo sudah dipotong sejak pesanan dibuat.
	if next == domain.TripCancelled {
		if trip.PaymentMethod == domain.PaymentMethodWallet {
			_, _ = s.wallets.Credit(ctx, trip.PassengerID, trip.FareIDR)
		}
		// Poin yang sempat dipakai saat memesan dikembalikan agar tidak hangus.
		if trip.PointsRedeemed > 0 && s.points != nil {
			_, _ = s.points.Credit(ctx, trip.PassengerID, trip.PointsRedeemed, trip.ID, domain.PointReasonCancelRefund)
		}
	}

	s.publish(ctx, trip, actor)
	return trip, nil
}

// awardPoints mengkreditkan poin bonus perjalanan ke saldo penumpang. Poin yang
// diperoleh sudah dihitung dan disimpan pada trip sebelum pemanggilan ini.
func (s *Service) awardPoints(ctx context.Context, trip *domain.Trip) {
	if s.points == nil || trip.PassengerID == "" || trip.PointsEarned <= 0 {
		return
	}
	_, _ = s.points.Credit(ctx, trip.PassengerID, trip.PointsEarned, trip.ID, domain.PointReasonTripBonus)
}

// publish menyebarkan pembaruan trip ke seluruh pihak terkait.
func (s *Service) publish(ctx context.Context, trip *domain.Trip, actor Actor) {
	event := domain.Event{Type: domain.EventTripUpdated, TripID: trip.ID, Data: trip}
	_ = s.pub.PublishTrip(ctx, trip.ID, event)
	_ = s.pub.PublishUser(ctx, trip.PassengerID, event)
	if trip.DriverID != "" {
		_ = s.pub.PublishUser(ctx, trip.DriverID, event)
	}
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAdminAlert, TripID: trip.ID,
		Data: map[string]any{"event": "trip_status_changed", "status": string(trip.Status), "actor_role": string(actor.Role)},
	})
}

func canView(trip *domain.Trip, actor Actor) bool {
	switch actor.Role {
	case domain.RoleAdmin:
		return true
	case domain.RoleDriver:
		return trip.DriverID == actor.ID
	default:
		return trip.PassengerID == actor.ID
	}
}

func canControl(trip *domain.Trip, actor Actor) bool {
	if actor.Role == domain.RoleAdmin {
		return true
	}
	return trip.PassengerID == actor.ID || trip.DriverID == actor.ID
}
