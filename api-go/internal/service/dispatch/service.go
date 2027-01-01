// Package dispatch menawarkan order ke driver terdekat (Redis GEO) dan
// mengamankan pengambilan order secara atomik.
package dispatch

import (
	"context"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Options menampung parameter penawaran order.
type Options struct {
	SearchRadiusKM float64
	MaxCandidates  int
	OfferTTL       time.Duration
}

// Service mengatur penawaran dan pengambilan order.
type Service struct {
	trips  domain.TripRepository
	geo    domain.DriverGeoIndex
	offers domain.OfferStore
	locks  domain.LockStore
	pub    domain.EventPublisher
	clock  domain.Clock
	opts   Options
}

// New membuat layanan dispatch baru.
func New(
	trips domain.TripRepository,
	geo domain.DriverGeoIndex,
	offers domain.OfferStore,
	locks domain.LockStore,
	pub domain.EventPublisher,
	clock domain.Clock,
	opts Options,
) *Service {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	if opts.SearchRadiusKM <= 0 {
		opts.SearchRadiusKM = 8
	}
	if opts.MaxCandidates <= 0 {
		opts.MaxCandidates = 5
	}
	if opts.OfferTTL <= 0 {
		opts.OfferTTL = 45 * time.Second
	}
	return &Service{
		trips: trips, geo: geo, offers: offers,
		locks: locks, pub: pub, clock: clock, opts: opts,
	}
}

// Offer menawarkan trip ke driver terdekat yang relevan.
// Mengembalikan jumlah driver yang benar-benar menerima tawaran.
func (s *Service) Offer(ctx context.Context, trip *domain.Trip) (int, error) {
	if trip == nil || !trip.Status.IsActive() {
		return 0, nil
	}

	vehicle := trip.VehicleType
	candidates, err := s.geo.Search(ctx, trip.Pickup, s.opts.SearchRadiusKM, &vehicle, s.opts.MaxCandidates*3)
	if err != nil {
		return 0, err
	}

	now := s.clock.Now()
	expiresAt := now.Add(s.opts.OfferTTL)
	offered := 0

	for _, candidate := range candidates {
		if offered >= s.opts.MaxCandidates {
			break
		}
		declined, err := s.offers.HasDeclined(ctx, trip.ID, candidate.DriverID)
		if err != nil {
			return offered, err
		}
		if declined {
			continue
		}
		if s.driverBusy(ctx, candidate.DriverID) {
			continue
		}

		offer := domain.Offer{
			TripID:         trip.ID,
			DriverID:       candidate.DriverID,
			VehicleType:    vehicle,
			Pickup:         trip.Pickup,
			Dropoff:        trip.Dropoff,
			PickupAddress:  trip.PickupAddress,
			DropoffAddress: trip.DropoffAddress,
			DistanceKM:     trip.DistanceKM,
			FareIDR:        trip.FareIDR,
			PassengerName:  trip.PassengerName,
			DriverDistance: candidate.DistanceKM,
			ExpiresAt:      expiresAt,
			CreatedAt:      now,
		}
		if err := s.offers.Put(ctx, offer, s.opts.OfferTTL); err != nil {
			return offered, err
		}
		_ = s.pub.PublishUser(ctx, candidate.DriverID, domain.Event{
			Type: domain.EventTripOffer, TripID: trip.ID, UserID: candidate.DriverID, Data: offer,
		})
		offered++
	}

	return offered, nil
}

// driverBusy melaporkan apakah driver sedang menangani trip aktif.
func (s *Service) driverBusy(ctx context.Context, driverID string) bool {
	active, err := s.trips.ActiveByDriver(ctx, driverID)
	return err == nil && active != nil
}

// Accept mengambil order secara atomik untuk seorang driver.
func (s *Service) Accept(ctx context.Context, tripID, driverID string) (*domain.Trip, error) {
	lockKey := "dispatch:accept:" + tripID
	acquired, err := s.locks.Acquire(ctx, lockKey, driverID, 15*time.Second)
	if err != nil {
		return nil, err
	}
	if !acquired {
		return nil, domain.ErrConflict(domain.CodeConflict, "order sedang diproses driver lain")
	}
	defer func() { _, _ = s.locks.Release(ctx, lockKey, driverID) }()

	offer, found, err := s.offers.Get(ctx, tripID, driverID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, domain.ErrConflict(domain.CodeConflict, "tawaran sudah kedaluwarsa atau tidak tersedia")
	}
	declined, err := s.offers.HasDeclined(ctx, tripID, driverID)
	if err != nil {
		return nil, err
	}
	if declined {
		return nil, domain.ErrConflict(domain.CodeConflict, "tawaran sudah ditolak sebelumnya")
	}

	// Pemeriksaan cepat: driver yang masih memegang perjalanan aktif tidak
	// boleh mengambil order kedua. Index unik parsial di database tetap menjadi
	// penjaga terakhir bila dua permintaan lolos bersamaan.
	if active, activeErr := s.trips.ActiveByDriver(ctx, driverID); activeErr == nil && active != nil {
		return nil, domain.ErrConflict(domain.CodeConflict, "selesaikan perjalanan aktif sebelum mengambil order baru").
			WithDetail("active_trip_id", active.ID)
	}

	now := s.clock.Now()
	if err := s.trips.AttachDriver(ctx, tripID, driverID, now, domain.TripRequested); err != nil {
		return nil, err
	}

	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return nil, err
	}

	_ = s.trips.AddEvent(ctx, &domain.TripEvent{
		TripID:     tripID,
		ActorID:    driverID,
		ActorRole:  string(domain.RoleDriver),
		FromStatus: domain.TripRequested,
		ToStatus:   domain.TripDriverAssigned,
		Payload: map[string]any{
			"driver_distance_km": offer.DriverDistance,
		},
	})

	// Bersihkan tawaran driver ini dan tandai order sudah terisi.
	_ = s.offers.ClearTrip(ctx, tripID, []string{driverID})

	_ = s.pub.PublishTrip(ctx, tripID, domain.Event{Type: domain.EventTripUpdated, TripID: tripID, Data: trip})
	_ = s.pub.PublishUser(ctx, trip.PassengerID, domain.Event{
		Type: domain.EventTripUpdated, TripID: tripID, UserID: trip.PassengerID, Data: trip,
	})
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAdminAlert, TripID: tripID,
		Data: map[string]any{"event": "driver_assigned", "driver_id": driverID},
	})
	return trip, nil
}

// Decline menandai driver menolak order dan menawarkannya ke driver berikutnya.
func (s *Service) Decline(ctx context.Context, tripID, driverID string) error {
	_, found, err := s.offers.Get(ctx, tripID, driverID)
	if err != nil {
		return err
	}
	if err := s.offers.Decline(ctx, tripID, driverID, 10*time.Minute); err != nil {
		return err
	}
	if !found {
		return nil
	}

	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		if domain.AsAPIError(err).Code == domain.CodeNotFound {
			return nil
		}
		return err
	}
	if trip.Status == domain.TripRequested {
		_, _ = s.Offer(ctx, trip)
	}
	return nil
}
