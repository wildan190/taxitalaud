// Package drivers mengatur sisi driver: profil, toggle online/offline,
// heartbeat posisi (Redis GEO + PostgreSQL), tawaran order, dan pendapatan.
package drivers

import (
	"context"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/dispatch"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geofence"
)

// DefaultHeartbeatTTL adalah masa berlaku posisi driver di Redis.
// Bila driver berhenti mengirim posisi selama TTL ini, driver dianggap offline.
const DefaultHeartbeatTTL = 2 * time.Minute

// Options menampung parameter layanan driver.
type Options struct {
	HeartbeatTTL time.Duration
}

// LocationResult adalah hasil penyimpanan posisi driver.
type LocationResult struct {
	Accepted            bool
	HeartbeatTTLSeconds int
	UpdatedAt           time.Time
}

// Service mengatur seluruh operasi sisi driver.
type Service struct {
	drivers  domain.DriverRepository
	trips    domain.TripRepository
	geo      domain.DriverGeoIndex
	offers   domain.OfferStore
	dispatch *dispatch.Service
	geofence *geofence.Service
	pub      domain.EventPublisher
	clock    domain.Clock
	opts     Options
}

// New membuat layanan driver baru.
func New(
	drivers domain.DriverRepository,
	trips domain.TripRepository,
	geo domain.DriverGeoIndex,
	offers domain.OfferStore,
	dispatcher *dispatch.Service,
	geofenceSvc *geofence.Service,
	pub domain.EventPublisher,
	clock domain.Clock,
	opts Options,
) *Service {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	if opts.HeartbeatTTL <= 0 {
		opts.HeartbeatTTL = DefaultHeartbeatTTL
	}
	return &Service{
		drivers: drivers, trips: trips, geo: geo, offers: offers,
		dispatch: dispatcher, geofence: geofenceSvc, pub: pub, clock: clock, opts: opts,
	}
}

// Me mengambil profil driver milik akun yang sedang login.
func (s *Service) Me(ctx context.Context, driverID string) (*domain.Driver, error) {
	return s.drivers.ByID(ctx, driverID)
}

// SetStatus mengubah status online driver. Untuk masuk online, driver wajib
// sudah disetujui admin dan mengirim koordinat yang berada di dalam geofence.
func (s *Service) SetStatus(ctx context.Context, driverID string, online bool, point *domain.GeoPoint) (*domain.Driver, error) {
	driver, err := s.drivers.ByID(ctx, driverID)
	if err != nil {
		return nil, err
	}

	if online {
		if !driver.Status.CanGoOnline() {
			return nil, domain.ErrDriverNotApproved(string(driver.Status))
		}
		if point == nil || !point.Valid() {
			return nil, domain.ErrValidation("koordinat wajib disertakan saat masuk online")
		}
		if err := s.geofence.EnsureInside(ctx, *point); err != nil {
			return nil, err
		}
		if err := s.drivers.SetOnline(ctx, driverID, true); err != nil {
			return nil, err
		}
		if err := s.pushLocation(ctx, driver, *point); err != nil {
			return nil, err
		}
		driver.IsOnline = true
		driver.LastPoint = point
		now := s.clock.Now()
		driver.LastLocationAt = &now
	} else {
		if err := s.drivers.SetOnline(ctx, driverID, false); err != nil {
			return nil, err
		}
		if err := s.geo.Remove(ctx, driverID); err != nil {
			return nil, err
		}
		driver.IsOnline = false
	}

	_ = s.pub.PublishUser(ctx, driverID, domain.Event{
		Type: domain.EventDriverStatus, UserID: driverID,
		Data: map[string]any{"is_online": driver.IsOnline, "vehicle_type": string(driver.VehicleType)},
	})
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventDriverStatus, UserID: driverID,
		Data: map[string]any{"is_online": driver.IsOnline},
	})
	return driver, nil
}

// UpdateLocation menyimpan posisi driver (heartbeat) setelah divalidasi geofence.
// Posisi hanya dimasukkan ke indeks GEO bila driver sedang online.
func (s *Service) UpdateLocation(ctx context.Context, driverID string, point domain.GeoPoint) (LocationResult, error) {
	if !point.Valid() {
		return LocationResult{}, domain.ErrValidation("koordinat driver tidak valid")
	}
	if err := s.geofence.EnsureInside(ctx, point); err != nil {
		return LocationResult{}, err
	}

	driver, err := s.drivers.ByID(ctx, driverID)
	if err != nil {
		return LocationResult{}, err
	}
	heartbeat, err := s.geo.Heartbeat(ctx, driverID)
	if err != nil {
		return LocationResult{}, err
	}
	online := heartbeat != nil

	if online {
		if err := s.pushLocation(ctx, driver, point); err != nil {
			return LocationResult{}, err
		}
	} else {
		now := s.clock.Now()
		if err := s.drivers.UpdateLocation(ctx, driverID, point, now); err != nil {
			return LocationResult{}, err
		}
	}

	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventDriverLocation, UserID: driverID,
		Data: map[string]any{"point": point, "is_online": online},
	})

	// Kabari penumpang trip aktif bahwa driver sedang bergerak (menuju jemput
	// atau tujuan) agar petanya menampilkan posisi driver yang mendekat.
	// Dikirim ke kanal pengguna penumpang sehingga tidak bergantung pada
	// langganan kanal trip dan tidak menggandakan pesan.
	if trip, tripErr := s.trips.ActiveByDriver(ctx, driverID); tripErr == nil && trip != nil {
		_ = s.pub.PublishUser(ctx, trip.PassengerID, domain.Event{
			Type: domain.EventDriverLocation, TripID: trip.ID, UserID: driverID,
			Data: map[string]any{"driver_id": driverID, "point": point},
		})
	}
	return LocationResult{
		Accepted:            true,
		HeartbeatTTLSeconds: int(s.opts.HeartbeatTTL.Seconds()),
		UpdatedAt:           s.clock.Now(),
	}, nil
}

// Offers mengambil tawaran order aktif milik seorang driver.
// Dipakai klien sebagai cadangan polling saat koneksi realtime buruk.
func (s *Service) Offers(ctx context.Context, driverID string) ([]domain.Offer, error) {
	return s.offers.List(ctx, driverID)
}

// Accept mengambil tawaran order secara atomik.
func (s *Service) Accept(ctx context.Context, tripID, driverID string) (*domain.Trip, error) {
	return s.dispatch.Accept(ctx, tripID, driverID)
}

// Decline menolak tawaran order sehingga tidak ditawarkan lagi ke driver ini.
func (s *Service) Decline(ctx context.Context, tripID, driverID string) error {
	return s.dispatch.Decline(ctx, tripID, driverID)
}

// Earnings merekap pendapatan harian seorang driver.
func (s *Service) Earnings(ctx context.Context, driverID string, day time.Time) (domain.DriverEarnings, error) {
	return s.trips.Earnings(ctx, driverID, day)
}

// pushLocation menyimpan posisi driver ke Redis GEO dan PostgreSQL.
func (s *Service) pushLocation(ctx context.Context, driver *domain.Driver, point domain.GeoPoint) error {
	now := s.clock.Now()
	heartbeat := domain.DriverHeartbeat{
		DriverID:         driver.UserID,
		VehicleType:      driver.VehicleType,
		Rating:           driver.Rating,
		Status:           driver.Status,
		CanServeDelivery: driver.CanServeDelivery,
		At:               now,
	}
	if err := s.geo.SetLocation(ctx, driver.UserID, heartbeat, point, s.opts.HeartbeatTTL); err != nil {
		return err
	}
	return s.drivers.UpdateLocation(ctx, driver.UserID, point, now)
}
