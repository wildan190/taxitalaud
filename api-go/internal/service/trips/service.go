// Package trips mengatur estimasi tarif, pemesanan, dan siklus hidup perjalanan.
package trips

import (
	"context"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/dispatch"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geofence"
)

// Options menampung parameter perhitungan jarak dan durasi.
type Options struct {
	RoadFactor      float64
	AverageSpeedKMH float64
	// Router opsional: bila diisi, jarak/durasi diambil dari layanan perutean
	// (mis. OSRM). Bila nil atau gagal, dipakai perkiraan garis lurus.
	Router Router
}

// Router menghitung jarak tempuh (km), durasi (menit), dan geometri rute
// berkendara antara dua titik memakai layanan perutean daring.
type Router interface {
	Route(ctx context.Context, from, to domain.GeoPoint) (domain.RouteMetrics, error)
}

// Actor adalah pemanggil yang memicu sebuah aksi.
type Actor struct {
	ID   string
	Role domain.Role
}

// CreateInput adalah payload pembuatan trip.
type CreateInput struct {
	Pickup         domain.GeoPoint
	Dropoff        domain.GeoPoint
	PickupAddress  string
	DropoffAddress string
	VehicleType    domain.VehicleType
	PaymentMethod  domain.PaymentMethod
}

// EstimateResult adalah hasil estimasi tarif.
type EstimateResult struct {
	Quote           domain.Quote
	Options         []domain.Quote
	PaymentMethods  []domain.PaymentMethod
	AverageSpeedKMH float64
	// Geometry adalah geometri rute (array titik [lat,lng]) bila perutean
	// tersedia; kosong bila perutean tidak dikonfigurasi atau gagal.
	Geometry []domain.GeoPoint
}

// Service mengatur alur perjalanan penumpang dan driver.
type Service struct {
	trips    domain.TripRepository
	pricing  domain.PricingRepository
	payments domain.PaymentSettingsRepository
	users    domain.UserRepository
	drivers  domain.DriverRepository
	geofence *geofence.Service
	dispatch *dispatch.Service
	pub      domain.EventPublisher
	clock    domain.Clock
	opts     Options
	router   Router
}

// New membuat layanan perjalanan baru.
func New(
	trips domain.TripRepository,
	pricing domain.PricingRepository,
	payments domain.PaymentSettingsRepository,
	users domain.UserRepository,
	drivers domain.DriverRepository,
	geo *geofence.Service,
	dispatcher *dispatch.Service,
	pub domain.EventPublisher,
	clock domain.Clock,
	opts Options,
) *Service {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	if opts.RoadFactor < 1 {
		opts.RoadFactor = domain.RoadFactorDefault
	}
	if opts.AverageSpeedKMH <= 0 {
		opts.AverageSpeedKMH = 28
	}
	return &Service{
		trips: trips, pricing: pricing, payments: payments, users: users, drivers: drivers,
		geofence: geo, dispatch: dispatcher, pub: pub, clock: clock, opts: opts, router: opts.Router,
	}
}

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

// Create membuat trip baru lalu menawarkannya ke driver terdekat.
func (s *Service) Create(ctx context.Context, passengerID string, in CreateInput) (*domain.Trip, int, error) {
	if !in.VehicleType.Valid() {
		return nil, 0, domain.ErrValidation("jenis kendaraan harus TAXI atau OJEK")
	}
	if err := s.geofence.EnsureInside(ctx, in.Pickup, in.Dropoff); err != nil {
		return nil, 0, err
	}

	active, err := s.trips.ActiveByPassenger(ctx, passengerID)
	if err == nil && active != nil {
		return nil, 0, domain.ErrConflict(domain.CodeConflict, "masih ada perjalanan aktif").
			WithDetail("active_trip_id", active.ID)
	}
	if err != nil && domain.AsAPIError(err).Code != domain.CodeNotFound {
		return nil, 0, err
	}

	pricing, err := s.pricing.ByVehicleType(ctx, in.VehicleType)
	if err != nil {
		return nil, 0, err
	}
	paymentMethod, err := s.resolvePaymentMethod(ctx, in.PaymentMethod)
	if err != nil {
		return nil, 0, err
	}
	passenger, err := s.users.ByID(ctx, passengerID)
	if err != nil {
		return nil, 0, err
	}

	distance, duration := s.rideMetrics(ctx, in.Pickup, in.Dropoff)
	quote := pricing.QuoteFromDistance(distance, duration)
	now := s.clock.Now()

	trip := &domain.Trip{
		ID:             uuid.NewString(),
		PassengerID:    passengerID,
		PassengerName:  passenger.FullName,
		Status:         domain.TripRequested,
		VehicleType:    in.VehicleType,
		Pickup:         in.Pickup,
		PickupAddress:  in.PickupAddress,
		Dropoff:        in.Dropoff,
		DropoffAddress: in.DropoffAddress,
		DistanceKM:     distance,
		DurationMin:    duration,
		FareIDR:        quote.Total,
		Quote:          quote,
		PaymentMethod:  paymentMethod,
		PaymentStatus:  domain.PaymentStatusNone,
		RequestedAt:    now,
	}
	if err := s.trips.Create(ctx, trip); err != nil {
		return nil, 0, err
	}
	_ = s.trips.AddEvent(ctx, &domain.TripEvent{
		TripID:     trip.ID,
		ActorID:    passengerID,
		ActorRole:  string(domain.RolePassenger),
		FromStatus: domain.TripStatus(""),
		ToStatus:   domain.TripRequested,
	})

	offered, offerErr := s.dispatch.Offer(ctx, trip)

	_ = s.pub.PublishUser(ctx, passengerID, domain.Event{
		Type: domain.EventTripUpdated, TripID: trip.ID, UserID: passengerID, Data: trip,
	})
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAdminAlert, TripID: trip.ID,
		Data: map[string]any{"event": "trip_requested", "vehicle_type": trip.VehicleType, "offered_drivers": offered},
	})
	if offerErr != nil {
		return trip, offered, nil
	}
	return trip, offered, nil
}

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

	if next == domain.TripCompleted && trip.DriverID != "" {
		_ = s.drivers.IncrementTrips(ctx, trip.DriverID)
	}

	s.publish(ctx, trip, actor)
	return trip, nil
}

// Rate mencatat penilaian penumpang atas perjalanan yang sudah selesai.
// Mengembalikan penilaian tersimpan beserta agregat rating driver terbaru.
func (s *Service) Rate(
	ctx context.Context,
	tripID string,
	actor Actor,
	score int,
	comment string,
) (*domain.TripRating, *domain.DriverRating, error) {
	if score < 1 || score > 5 {
		return nil, nil, domain.ErrValidation("penilaian harus bernilai 1 sampai 5")
	}

	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return nil, nil, err
	}
	if actor.Role != domain.RolePassenger || trip.PassengerID != actor.ID {
		return nil, nil, domain.ErrForbidden("hanya penumpang perjalanan ini yang dapat menilai")
	}
	if trip.Status != domain.TripCompleted {
		return nil, nil, domain.ErrConflict(domain.CodeConflict, "perjalanan belum selesai sehingga belum dapat dinilai").
			WithDetail("trip_status", string(trip.Status))
	}
	if trip.DriverID == "" {
		return nil, nil, domain.ErrConflict(domain.CodeConflict, "perjalanan ini tidak memiliki driver untuk dinilai")
	}

	rating := &domain.TripRating{
		TripID:      trip.ID,
		PassengerID: trip.PassengerID,
		DriverID:    trip.DriverID,
		Score:       score,
		Comment:     strings.TrimSpace(comment),
	}
	aggregate, err := s.trips.AddRating(ctx, rating)
	if err != nil {
		return nil, nil, err
	}

	_ = s.trips.AddEvent(ctx, &domain.TripEvent{
		TripID:     trip.ID,
		ActorID:    actor.ID,
		ActorRole:  string(actor.Role),
		FromStatus: domain.TripCompleted,
		ToStatus:   domain.TripCompleted,
		Payload:    map[string]any{"event": "trip_rated", "score": score},
	})
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAdminAlert, TripID: trip.ID,
		Data: map[string]any{
			"event":          "trip_rated",
			"driver_id":      trip.DriverID,
			"score":          score,
			"driver_rating":  aggregate.Rating,
			"driver_ratings": aggregate.Count,
		},
	})
	return rating, aggregate, nil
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

// resolvePaymentMethod menentukan metode pembayaran sebuah trip. Metode kosong
// berarti penumpang memakai metode aktif pertama yang tersedia.
func (s *Service) resolvePaymentMethod(ctx context.Context, requested domain.PaymentMethod) (domain.PaymentMethod, error) {
	settings, err := s.payments.Get(ctx)
	if err != nil {
		return "", err
	}
	if !requested.Valid() {
		methods := settings.Methods()
		if len(methods) == 0 {
			return "", domain.ErrConflict(domain.CodeConflict, "belum ada metode pembayaran yang aktif")
		}
		return methods[0], nil
	}
	if !settings.Allow(requested) {
		return "", domain.ErrValidation("metode pembayaran " + string(requested) + " sedang tidak tersedia")
	}
	return requested, nil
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
