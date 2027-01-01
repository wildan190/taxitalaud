// Package admin mengatur operasi panel admin: KPI dashboard, verifikasi driver,
// pembuatan akun, konfigurasi tarif, geofence, monitoring trip, audit, dan pengumuman.
package admin

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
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
		geofence: geofenceSvc, announcements: announcements, pois: pois, audit: audit,
		geo: geo, pub: pub, clock: clock, log: log, opts: opts,
	}
}

// Stats menghitung KPI dashboard untuk hari berjalan.
func (s *Service) Stats(ctx context.Context) (domain.TripStats, error) {
	now := s.clock.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return s.trips.Stats(ctx, day)
}

// Drivers mengambil daftar driver beserta total baris dan ringkasan status.
func (s *Service) Drivers(ctx context.Context, f domain.DriverFilter) ([]domain.Driver, int, domain.DriverSummary, error) {
	items, total, err := s.drivers.List(ctx, f)
	if err != nil {
		return nil, 0, domain.DriverSummary{}, err
	}
	summary, err := s.drivers.Summary(ctx)
	if err != nil {
		return nil, 0, domain.DriverSummary{}, err
	}
	return items, total, summary, nil
}

// DriverDetail mengambil profil driver beserta berkas verifikasinya.
func (s *Service) DriverDetail(ctx context.Context, driverID string) (*domain.Driver, []domain.DriverDocument, error) {
	driver, err := s.drivers.ByID(ctx, driverID)
	if err != nil {
		return nil, nil, err
	}
	documents, err := s.drivers.Documents(ctx, driverID)
	if err != nil {
		return nil, nil, err
	}
	return driver, documents, nil
}

// VerifyDriver mengubah status verifikasi driver. Driver yang tidak lagi
// disetujui dipaksa offline agar tidak menerima order.
func (s *Service) VerifyDriver(ctx context.Context, actor Actor, driverID string, status domain.DriverStatus, note string) (*domain.Driver, error) {
	if !status.Valid() {
		return nil, domain.ErrValidation("status driver tidak dikenal")
	}
	driver, err := s.drivers.ByID(ctx, driverID)
	if err != nil {
		return nil, err
	}

	before := map[string]any{"status": string(driver.Status), "is_online": driver.IsOnline}
	if err := s.drivers.SetStatus(ctx, driverID, status); err != nil {
		return nil, err
	}
	if !status.CanGoOnline() && driver.IsOnline {
		if err := s.drivers.SetOnline(ctx, driverID, false); err != nil {
			return nil, err
		}
		if err := s.geo.Remove(ctx, driverID); err != nil {
			return nil, err
		}
		driver.IsOnline = false
	}
	driver.Status = status

	s.record(ctx, actor, "driver.verify", "driver", driverID, before, map[string]any{
		"status": string(status), "note": note,
	})
	_ = s.pub.PublishUser(ctx, driverID, domain.Event{
		Type: domain.EventDriverStatus, UserID: driverID,
		Data: map[string]any{"status": string(status), "note": note},
	})
	return driver, nil
}

// CreateUser membuat akun baru, sekaligus profil driver bila peran DRIVER diminta.
func (s *Service) CreateUser(ctx context.Context, actor Actor, in CreateUserInput) (*domain.User, *domain.Driver, error) {
	fullName := strings.TrimSpace(in.FullName)
	email := strings.TrimSpace(in.Email)
	phone := strings.TrimSpace(in.Phone)

	if fullName == "" {
		return nil, nil, domain.ErrValidation("nama lengkap wajib diisi")
	}
	if len(in.Password) < 8 {
		return nil, nil, domain.ErrValidation("kata sandi minimal 8 karakter")
	}
	if email == "" && phone == "" {
		return nil, nil, domain.ErrValidation("email atau nomor telepon wajib diisi")
	}
	if len(in.Roles) == 0 {
		return nil, nil, domain.ErrValidation("minimal satu peran wajib dipilih")
	}

	roles := make([]domain.Role, 0, len(in.Roles))
	for _, role := range in.Roles {
		if !role.Valid() {
			return nil, nil, domain.ErrValidation("peran tidak dikenal")
		}
		roles = append(roles, role)
	}
	hasDriver := containsRole(roles, domain.RoleDriver)
	if hasDriver {
		if in.Driver == nil {
			return nil, nil, domain.ErrValidation("profil kendaraan wajib diisi untuk peran DRIVER")
		}
		if !in.Driver.VehicleType.Valid() {
			return nil, nil, domain.ErrValidation("jenis kendaraan harus TAXI atau OJEK")
		}
		if strings.TrimSpace(in.Driver.LicenseNumber) == "" || strings.TrimSpace(in.Driver.VehiclePlate) == "" {
			return nil, nil, domain.ErrValidation("nomor SIM dan plat kendaraan wajib diisi")
		}
	}

	for _, identity := range []string{email, phone} {
		if identity == "" {
			continue
		}
		if _, err := s.users.ByLogin(ctx, identity); err == nil {
			return nil, nil, domain.ErrConflict(domain.CodeConflict, "email atau nomor telepon sudah terdaftar")
		} else if domain.AsAPIError(err).Code != domain.CodeNotFound {
			return nil, nil, err
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.opts.BcryptCost)
	if err != nil {
		return nil, nil, domain.ErrInternal("gagal mengenkripsi kata sandi")
	}

	user := &domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		FullName:     fullName,
		Roles:        roles,
		ActiveRole:   roles[0],
		Status:       domain.UserStatusActive,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, nil, err
	}

	var driver *domain.Driver
	if hasDriver {
		driver = &domain.Driver{
			UserID:        user.ID,
			FullName:      user.FullName,
			Phone:         user.Phone,
			LicenseNumber: strings.TrimSpace(in.Driver.LicenseNumber),
			VehicleType:   in.Driver.VehicleType,
			VehiclePlate:  strings.TrimSpace(in.Driver.VehiclePlate),
			VehicleBrand:  strings.TrimSpace(in.Driver.VehicleBrand),
			VehicleColor:  strings.TrimSpace(in.Driver.VehicleColor),
			Status:        domain.DriverStatusPending,
		}
		if err := s.drivers.Upsert(ctx, driver); err != nil {
			return nil, nil, err
		}
	}

	s.record(ctx, actor, "user.create", "user", user.ID, nil, map[string]any{
		"email": user.Email, "phone": user.Phone, "roles": domain.RolesToStrings(roles),
	})
	return user, driver, nil
}

// Pricing mengambil seluruh konfigurasi tarif.
func (s *Service) Pricing(ctx context.Context) ([]domain.Pricing, error) {
	return s.pricing.List(ctx, false)
}

// UpdatePricing menyimpan konfigurasi tarif satu jenis layanan.
func (s *Service) UpdatePricing(ctx context.Context, actor Actor, pricing *domain.Pricing) (*domain.Pricing, error) {
	if err := pricing.Validate(); err != nil {
		return nil, err
	}
	pricing.UpdatedBy = actor.ID
	if err := s.pricing.Upsert(ctx, pricing); err != nil {
		return nil, err
	}
	updated, err := s.pricing.ByVehicleType(ctx, pricing.VehicleType)
	if err != nil {
		return nil, err
	}
	s.record(ctx, actor, "pricing.update", "pricing", updated.ID, nil, map[string]any{
		"vehicle_type": string(updated.VehicleType),
		"base_fare":    updated.BaseFare,
		"per_km":       updated.PerKM,
		"minimum_fare": updated.MinimumFare,
	})
	return updated, nil
}

// PaymentSettings mengambil konfigurasi pembayaran yang berlaku.
func (s *Service) PaymentSettings(ctx context.Context) (*domain.PaymentSettings, error) {
	return s.payments.Get(ctx)
}

// UpdatePaymentSettings menyimpan konfigurasi pembayaran baru. Kredensial
// Midtrans sengaja tidak ditulis ke catatan audit.
func (s *Service) UpdatePaymentSettings(ctx context.Context, actor Actor, settings *domain.PaymentSettings) (*domain.PaymentSettings, error) {
	settings.MidtransServerKey = strings.TrimSpace(settings.MidtransServerKey)
	settings.MidtransClientKey = strings.TrimSpace(settings.MidtransClientKey)
	settings.MidtransMerchantID = strings.TrimSpace(settings.MidtransMerchantID)
	if err := settings.Validate(); err != nil {
		return nil, err
	}
	settings.UpdatedBy = actor.ID
	if err := s.payments.Save(ctx, settings); err != nil {
		return nil, err
	}
	updated, err := s.payments.Get(ctx)
	if err != nil {
		return nil, err
	}
	s.record(ctx, actor, "payment.update", "payment", "settings", nil, map[string]any{
		"cash_active":     updated.CashActive,
		"midtrans_active": updated.MidtransActive,
		"midtrans_mode":   string(updated.MidtransMode),
	})
	return updated, nil
}

// Geofence mengambil konfigurasi batas wilayah Talaud yang berlaku.
func (s *Service) Geofence(ctx context.Context) (*domain.Geofence, error) {
	return s.geofence.Current(ctx)
}

// SaveGeofence menyimpan polygon geofence baru dan menyegarkan cache.
func (s *Service) SaveGeofence(ctx context.Context, actor Actor, geofenceInput *domain.Geofence) (*domain.Geofence, error) {
	if err := s.geofence.Save(ctx, geofenceInput, actor.ID); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "geofence.update", "geofence", geofenceInput.Name, nil, map[string]any{
		"polygons": len(geofenceInput.Polygons),
	})
	return s.geofence.Current(ctx)
}

// Monitoring mengambil titik trip aktif untuk peta monitoring admin.
// island opsional menyaring berdasarkan pulau titik jemput.
func (s *Service) Monitoring(ctx context.Context, island string) ([]domain.ActiveTripPoint, error) {
	return s.trips.ActivePoints(ctx, island)
}

// Trips mengambil daftar trip dengan saringan lengkap.
func (s *Service) Trips(ctx context.Context, f domain.TripFilter) ([]domain.Trip, int, error) {
	return s.trips.List(ctx, f)
}

// Audit mengambil riwayat catatan audit.
func (s *Service) Audit(ctx context.Context, entity, entityID string, limit, offset int) ([]domain.AuditEntry, int, error) {
	return s.audit.List(ctx, entity, entityID, limit, offset)
}

// Announcements mengambil daftar pengumuman.
func (s *Service) Announcements(ctx context.Context, activeOnly bool, limit int) ([]domain.Announcement, error) {
	return s.announcements.List(ctx, "", activeOnly, limit)
}

// POIs mengambil titik penting (termasuk nonaktif) untuk panel admin dengan
// paginasi, sekaligus total keseluruhan untuk navigasi halaman.
func (s *Service) POIs(ctx context.Context, limit, offset int) ([]domain.POI, int, error) {
	return s.pois.ListAll(ctx, limit, offset)
}

// CreatePOI membuat titik penting baru.
func (s *Service) CreatePOI(ctx context.Context, actor Actor, in POIInput) (*domain.POI, error) {
	poi, err := poiFromInput(in)
	if err != nil {
		return nil, err
	}
	poi.ID = uuid.NewString()
	if err := s.pois.Create(ctx, poi); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "poi.create", "poi", poi.ID, nil, map[string]any{
		"name": poi.Name, "category": string(poi.Category), "island": poi.Island,
	})
	return poi, nil
}

// UpdatePOI mengubah titik penting yang sudah ada.
func (s *Service) UpdatePOI(ctx context.Context, actor Actor, poiID string, in POIInput) (*domain.POI, error) {
	poi, err := poiFromInput(in)
	if err != nil {
		return nil, err
	}
	poi.ID = poiID
	if err := s.pois.Update(ctx, poi); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "poi.update", "poi", poi.ID, nil, map[string]any{
		"name": poi.Name, "category": string(poi.Category), "island": poi.Island,
	})
	return poi, nil
}

// DeletePOI menghapus titik penting.
func (s *Service) DeletePOI(ctx context.Context, actor Actor, poiID string) error {
	if err := s.pois.Delete(ctx, poiID); err != nil {
		return err
	}
	s.record(ctx, actor, "poi.delete", "poi", poiID, nil, nil)
	return nil
}

// poiFromInput memvalidasi payload admin menjadi entitas POI.
// Nama dan kategori wajib diisi, dan koordinat harus berada di dalam kotak
// pembatas wilayah Kabupaten Kepulauan Talaud.
func poiFromInput(in POIInput) (*domain.POI, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, domain.ErrValidation("nama poi wajib diisi")
	}
	category := domain.POICategory(strings.ToUpper(strings.TrimSpace(in.Category)))
	if !category.Valid() {
		return nil, domain.ErrValidation("kategori poi tidak dikenal")
	}
	island := strings.TrimSpace(in.Island)
	if island == "" {
		return nil, domain.ErrValidation("pulau poi wajib diisi")
	}
	point := domain.GeoPoint{Lat: in.Lat, Lng: in.Lng}
	if !point.Valid() || !talaudBounds.Contains(point) {
		return nil, domain.ErrValidation("koordinat poi harus berada di wilayah Kepulauan Talaud")
	}
	return &domain.POI{
		Name: name, Category: category, Island: island,
		Address: strings.TrimSpace(in.Address), Point: point, Active: true,
	}, nil
}

// talaudBounds adalah kotak pembatas wilayah Kabupaten Kepulauan Talaud
// (lat 3.63–5.60, lng 126.55–127.17) untuk validasi cepat koordinat POI.
var talaudBounds = domain.BoundingBox{MinLat: 3.63, MinLng: 126.55, MaxLat: 5.60, MaxLng: 127.17}

// CreateAnnouncement membuat pengumuman baru dan menyiarkannya ke klien.
func (s *Service) CreateAnnouncement(ctx context.Context, actor Actor, in AnnouncementInput) (*domain.Announcement, error) {
	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)
	if title == "" || body == "" {
		return nil, domain.ErrValidation("judul dan isi pengumuman wajib diisi")
	}
	audience := strings.ToUpper(strings.TrimSpace(in.Audience))
	if audience == "" {
		audience = "ALL"
	}
	if !validAudience(audience) {
		return nil, domain.ErrValidation("audiensi harus ALL, PASSENGER, atau DRIVER")
	}
	severity := strings.ToUpper(strings.TrimSpace(in.Severity))
	if severity == "" {
		severity = "INFO"
	}
	if !validSeverity(severity) {
		return nil, domain.ErrValidation("tingkat pengumuman harus INFO, WARNING, atau CRITICAL")
	}

	announcement := &domain.Announcement{
		ID:        uuid.NewString(),
		Title:     title,
		Body:      body,
		Audience:  audience,
		Severity:  severity,
		Active:    true,
		CreatedBy: actor.ID,
	}
	if err := s.announcements.Create(ctx, announcement); err != nil {
		return nil, err
	}

	s.record(ctx, actor, "announcement.create", "announcement", announcement.ID, nil, map[string]any{
		"title": title, "audience": audience, "severity": severity,
	})
	_ = s.pub.PublishAdmins(ctx, domain.Event{
		Type: domain.EventAnnouncement, Data: announcement,
	})
	return announcement, nil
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

func validAudience(audience string) bool {
	switch audience {
	case "ALL", "PASSENGER", "DRIVER":
		return true
	default:
		return false
	}
}

func validSeverity(severity string) bool {
	switch severity {
	case "INFO", "WARNING", "CRITICAL":
		return true
	default:
		return false
	}
}
