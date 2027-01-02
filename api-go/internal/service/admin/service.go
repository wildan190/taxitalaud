// Package admin mengatur operasi panel admin: KPI dashboard, verifikasi driver,
// pembuatan akun, konfigurasi tarif, geofence, monitoring trip, audit, dan pengumuman.
package admin

import (
	"context"
	"log/slog"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geofence"
	"golang.org/x/crypto/bcrypt"
)

// Options menampung parameter layanan admin.
type Options struct {
	BcryptCost int
}

// Actor adalah admin yang memicu sebuah aksi (dipakai untuk jejak audit).
type Actor struct {
	ID        string
	Role      domain.Role
	IP        string
	UserAgent string
}

// DriverProfileInput adalah data kendaraan saat admin membuat akun driver.
type DriverProfileInput struct {
	LicenseNumber string
	VehicleType   domain.VehicleType
	VehiclePlate  string
	VehicleBrand  string
	VehicleColor  string
}

// CreateUserInput adalah payload pembuatan akun oleh admin.
type CreateUserInput struct {
	Email    string
	Phone    string
	FullName string
	Password string
	Roles    []domain.Role
	Driver   *DriverProfileInput
}

// AnnouncementInput adalah payload pembuatan pengumuman.
type AnnouncementInput struct {
	Title    string
	Body     string
	Audience string
	Severity string
}

// POIInput adalah payload pembuatan/penyuntingan titik penting oleh admin.
type POIInput struct {
	Name     string
	Category string
	Island   string
	Address  string
	Lat      float64
	Lng      float64
}

// VoucherInput adalah payload pembuatan/penyuntingan voucher oleh admin.
type VoucherInput struct {
	Code          string
	Description   string
	DiscountType  string
	DiscountValue int64
	MaxDiscount   int64
	MinFare       int64
	Quota         int
	StartsAt      *time.Time
	EndsAt        *time.Time
	Active        *bool
}

// Service mengatur seluruh operasi panel admin.
type Service struct {
	users         domain.UserRepository
	drivers       domain.DriverRepository
	trips         domain.TripRepository
	pricing       domain.PricingRepository
	payments      domain.PaymentSettingsRepository
	geofence      *geofence.Service
	announcements domain.AnnouncementRepository
	pois          domain.POIRepository
	vouchers      domain.VoucherRepository
	audit         domain.AuditRepository
	geo           domain.DriverGeoIndex
	pub           domain.EventPublisher
	clock         domain.Clock
	log           *slog.Logger
	opts          Options
}

// New membuat layanan admin baru.
func New(
	users domain.UserRepository,
	drivers domain.DriverRepository,
	trips domain.TripRepository,
	pricing domain.PricingRepository,
	payments domain.PaymentSettingsRepository,
	geofenceSvc *geofence.Service,
	announcements domain.AnnouncementRepository,
	pois domain.POIRepository,
	vouchers domain.VoucherRepository,
	audit domain.AuditRepository,
	geo domain.DriverGeoIndex,
	pub domain.EventPublisher,
	clock domain.Clock,
	log *slog.Logger,
	opts Options,
) *Service {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	if log == nil {
		log = slog.Default()
	}
	if opts.BcryptCost < bcrypt.MinCost || opts.BcryptCost > bcrypt.MaxCost {
		opts.BcryptCost = bcrypt.DefaultCost
	}
	return &Service{
		users: users, drivers: drivers, trips: trips, pricing: pricing, payments: payments,
		geofence: geofenceSvc, announcements: announcements, pois: pois, vouchers: vouchers,
		audit: audit, geo: geo, pub: pub, clock: clock, log: log, opts: opts,
	}
}

// record menulis catatan audit. Kegagalan audit tidak menggagalkan operasi
// utama, tetapi dicatat agar tetap terlihat pada log.
func (s *Service) record(ctx context.Context, actor Actor, action, entity, entityID string, before, after map[string]any) {
	entry := &domain.AuditEntry{
		ActorID:   actor.ID,
		ActorRole: string(actor.Role),
		Action:    action,
		Entity:    entity,
		EntityID:  entityID,
		Before:    before,
		After:     after,
		IP:        actor.IP,
		UserAgent: actor.UserAgent,
	}
	if err := s.audit.Add(ctx, entry); err != nil {
		s.log.WarnContext(ctx, "gagal menulis catatan audit", "error", err, "action", action, "entity", entity)
	}
}

func containsRole(roles []domain.Role, target domain.Role) bool {
	for _, role := range roles {
		if role == target {
			return true
		}
	}
	return false
}
