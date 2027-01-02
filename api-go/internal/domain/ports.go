package domain

import (
	"context"
	"time"
)

// Clock memudahkan pengujian waktu.
type Clock interface {
	Now() time.Time
}

// SystemClock memakai waktu sistem.
type SystemClock struct{}

// Now mengembalikan waktu sekarang.
func (SystemClock) Now() time.Time { return time.Now() }

// ---------------------------------------------------------------------------
// Repository berbasis PostgreSQL
// ---------------------------------------------------------------------------

// UserRepository adalah port penyimpanan akun.
type UserRepository interface {
	Create(ctx context.Context, u *User) error
	ByID(ctx context.Context, id string) (*User, error)
	ByLogin(ctx context.Context, login string) (*User, error)
	UpdateActiveRole(ctx context.Context, id string, role Role) error
	UpdateStatus(ctx context.Context, id string, status UserStatus) error
	List(ctx context.Context, role Role, limit, offset int) ([]User, error)
}

// DriverFilter membatasi daftar driver pada panel admin.
type DriverFilter struct {
	Status      []DriverStatus
	VehicleType *VehicleType
	Query       string
	OnlineOnly  bool
	Limit       int
	Offset      int
}

// DriverRepository adalah port penyimpanan profil driver.
type DriverRepository interface {
	Upsert(ctx context.Context, d *Driver) error
	ByID(ctx context.Context, userID string) (*Driver, error)
	List(ctx context.Context, f DriverFilter) ([]Driver, int, error)
	SetStatus(ctx context.Context, userID string, status DriverStatus) error
	SetOnline(ctx context.Context, userID string, online bool) error
	UpdateLocation(ctx context.Context, userID string, p GeoPoint, at time.Time) error
	IncrementTrips(ctx context.Context, userID string) error
	Summary(ctx context.Context) (DriverSummary, error)
	Documents(ctx context.Context, userID string) ([]DriverDocument, error)
	CreateDocument(ctx context.Context, doc *DriverDocument) error
	ReviewDocument(ctx context.Context, docID string, status DriverStatus, note, reviewerID string) error
}

// TripRepository adalah port penyimpanan perjalanan.
type TripRepository interface {
	Create(ctx context.Context, t *Trip) error
	ByID(ctx context.Context, id string) (*Trip, error)
	ActiveByPassenger(ctx context.Context, passengerID string) (*Trip, error)
	ActiveByDriver(ctx context.Context, driverID string) (*Trip, error)
	// AttachDriver hanya berhasil bila trip masih berstatus expected.
	AttachDriver(ctx context.Context, tripID, driverID string, at time.Time, expected TripStatus) error
	// UpdateStatus hanya berhasil bila status saat ini sama dengan expected.
	UpdateStatus(ctx context.Context, t *Trip, expected TripStatus) error
	List(ctx context.Context, f TripFilter) ([]Trip, int, error)
	ActivePoints(ctx context.Context, island string) ([]ActiveTripPoint, error)
	Stats(ctx context.Context, day time.Time) (TripStats, error)
	AddEvent(ctx context.Context, e *TripEvent) error
	Events(ctx context.Context, tripID string) ([]TripEvent, error)
	Earnings(ctx context.Context, driverID string, day time.Time) (DriverEarnings, error)
	// AddRating menyimpan penilaian penumpang dan mengembalikan agregat
	// rating driver terbaru. Gagal bila trip sudah pernah dinilai.
	AddRating(ctx context.Context, rating *TripRating) (*DriverRating, error)
	// SavePaymentIntent menyimpan order_id, token Snap, dan rincian instruksi
	// pembayaran (kanal, nomor VA/bill, tautan QR) pada trip lalu menandai
	// pembayarannya menunggu penyelesaian.
	SavePaymentIntent(ctx context.Context, tripID, orderID, token string, charge PaymentCharge) error
	// ByPaymentOrderID mengambil trip berdasarkan order_id Midtrans; dipakai
	// untuk mencocokkan notifikasi webhook dengan perjalanannya.
	ByPaymentOrderID(ctx context.Context, orderID string) (*Trip, error)
	// SetPaymentStatus menetapkan status pembayaran sebuah trip.
	SetPaymentStatus(ctx context.Context, tripID string, status PaymentStatus) error
}

// PricingRepository adalah port konfigurasi tarif.
type PricingRepository interface {
	List(ctx context.Context, activeOnly bool) ([]Pricing, error)
	ByVehicleType(ctx context.Context, v VehicleType) (*Pricing, error)
	Upsert(ctx context.Context, p *Pricing) error
}

// PaymentSettingsRepository adalah port konfigurasi pembayaran.
type PaymentSettingsRepository interface {
	Get(ctx context.Context) (*PaymentSettings, error)
	Save(ctx context.Context, s *PaymentSettings) error
}

// GeofenceRepository adalah port konfigurasi batas wilayah.
type GeofenceRepository interface {
	ByName(ctx context.Context, name string) (*Geofence, error)
	Save(ctx context.Context, g *Geofence, updatedBy string) error
}

// POIRepository adalah port titik penting Talaud.
type POIRepository interface {
	List(ctx context.Context, island string, category POICategory, query string, limit int) ([]POI, error)
	Nearby(ctx context.Context, center GeoPoint, radiusKM float64, limit int) ([]POI, error)
	UpsertMany(ctx context.Context, pois []POI) (int, error)
	Islands(ctx context.Context) ([]string, error)
	// ListAll mengambil POI (termasuk yang nonaktif) untuk panel admin dengan
	// paginasi; mengembalikan baris halaman dan total keseluruhan.
	ListAll(ctx context.Context, limit, offset int) ([]POI, int, error)
	// Create menyimpan POI baru.
	Create(ctx context.Context, p *POI) error
	// Update mengubah POI yang sudah ada.
	Update(ctx context.Context, p *POI) error
	// Delete menghapus POI. Gagal bila tidak ditemukan.
	Delete(ctx context.Context, id string) error
}

// OTPCode adalah kode OTP yang dikirim ke telepon.
type OTPCode struct {
	ID         string
	Phone      string
	CodeHash   string
	Attempts   int
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

// OTPRepository adalah port penyimpanan kode OTP.
type OTPRepository interface {
	Create(ctx context.Context, code *OTPCode) error
	LatestActive(ctx context.Context, phone string) (*OTPCode, error)
	IncrementAttempts(ctx context.Context, id string) error
	Consume(ctx context.Context, id string, at time.Time) error
}

// AnnouncementRepository adalah port pengumuman.
type AnnouncementRepository interface {
	List(ctx context.Context, audience string, activeOnly bool, limit int) ([]Announcement, error)
	Create(ctx context.Context, a *Announcement) error
	SetActive(ctx context.Context, id string, active bool) error
}

// VoucherRepository adalah port penyimpanan voucher diskon.
type VoucherRepository interface {
	// List mengambil voucher dengan paginasi; mengembalikan baris halaman dan total.
	List(ctx context.Context, limit, offset int) ([]Voucher, int, error)
	// ByID mengambil voucher berdasarkan id.
	ByID(ctx context.Context, id string) (*Voucher, error)
	// ByCode mengambil voucher berdasarkan kode (tidak peka huruf besar/kecil).
	ByCode(ctx context.Context, code string) (*Voucher, error)
	// Create menyimpan voucher baru.
	Create(ctx context.Context, v *Voucher) error
	// Update mengubah voucher yang ada.
	Update(ctx context.Context, v *Voucher) error
	// Delete menghapus voucher. Gagal bila tidak ditemukan.
	Delete(ctx context.Context, id string) error
	// IncrementUsed menambah penghitung pemakaian voucher.
	IncrementUsed(ctx context.Context, id string) error
}

// AuditRepository adalah port catatan audit.
type AuditRepository interface {
	Add(ctx context.Context, entry *AuditEntry) error
	List(ctx context.Context, entity, entityID string, limit, offset int) ([]AuditEntry, int, error)
}

// WalletRepository adalah port saldo dompet penumpang.
type WalletRepository interface {
	// Get mengambil dompet pengguna; membuat dompet kosong bila belum ada.
	Get(ctx context.Context, userID string) (*Wallet, error)
	// Credit menambah saldo dompet dan mengembalikan saldo terbaru.
	Credit(ctx context.Context, userID string, amountIDR int64) (*Wallet, error)
	// Debit mengurangi saldo dompet; gagal (validation) bila tidak mencukupi.
	Debit(ctx context.Context, userID string, amountIDR int64) (*Wallet, error)
}

// TopUpRepository adalah port transaksi top-up saldo dompet.
type TopUpRepository interface {
	// Create menyimpan transaksi top-up baru (berstatus PENDING).
	Create(ctx context.Context, t *TopUp) error
	// ByID mengambil transaksi top-up berdasarkan id.
	ByID(ctx context.Context, id string) (*TopUp, error)
	// ByOrderID mengambil transaksi top-up berdasarkan order_id Midtrans.
	ByOrderID(ctx context.Context, orderID string) (*TopUp, error)
	// Settle menerapkan status top-up. Bila status baru PAID dan top-up masih
	// PENDING, saldo dompet pengguna ditambah tepat sekali (idempoten).
	Settle(ctx context.Context, id string, status TopUpStatus, paymentType string, at time.Time) error
	// List mengambil riwayat top-up dengan paginasi; mengembalikan baris halaman
	// dan total keseluruhan.
	List(ctx context.Context, f TopUpFilter) ([]TopUp, int, error)
}

// ---------------------------------------------------------------------------
// Port infrastruktur (Redis / realtime)
// ---------------------------------------------------------------------------

// NearbyDriver adalah hasil pencarian driver terdekat dari indeks geo.
type NearbyDriver struct {
	DriverID    string      `json:"driver_id"`
	Point       GeoPoint    `json:"point"`
	DistanceKM  float64     `json:"distance_km"`
	VehicleType VehicleType `json:"vehicle_type"`
	Rating      float64     `json:"rating"`
}

// DriverHeartbeat adalah metadata driver online yang punya TTL di Redis.
type DriverHeartbeat struct {
	DriverID         string       `json:"driver_id"`
	VehicleType      VehicleType  `json:"vehicle_type"`
	Rating           float64      `json:"rating"`
	Status           DriverStatus `json:"status"`
	CanServeDelivery bool         `json:"can_serve_delivery"`
	At               time.Time    `json:"at"`
}

// DriverGeoIndex adalah indeks posisi driver online berbasis Redis GEO.
type DriverGeoIndex interface {
	SetLocation(ctx context.Context, driverID string, heartbeat DriverHeartbeat, p GeoPoint, ttl time.Duration) error
	Heartbeat(ctx context.Context, driverID string) (*DriverHeartbeat, error)
	Remove(ctx context.Context, driverID string) error
	Search(ctx context.Context, center GeoPoint, radiusKM float64, vehicleType *VehicleType, limit int) ([]NearbyDriver, error)
	OnlineCount(ctx context.Context) (int, error)
}

// LockStore adalah kunci terdistribusi sederhana (SET NX EX + compare-and-del).
type LockStore interface {
	Acquire(ctx context.Context, key, owner string, ttl time.Duration) (bool, error)
	Release(ctx context.Context, key, owner string) (bool, error)
	Owner(ctx context.Context, key string) (string, error)
}

// Offer adalah tawaran order ke driver dengan batas waktu.
type Offer struct {
	TripID         string      `json:"trip_id"`
	DriverID       string      `json:"driver_id"`
	VehicleType    VehicleType `json:"vehicle_type"`
	Pickup         GeoPoint    `json:"pickup"`
	Dropoff        GeoPoint    `json:"dropoff"`
	PickupAddress  string      `json:"pickup_address"`
	DropoffAddress string      `json:"dropoff_address"`
	DistanceKM     float64     `json:"distance_km"`
	FareIDR        int64       `json:"fare_idr"`
	PassengerName  string      `json:"passenger_name"`
	DriverDistance float64     `json:"driver_distance_km"`
	ExpiresAt      time.Time   `json:"expires_at"`
	CreatedAt      time.Time   `json:"created_at"`
}

// OfferStore menyimpan tawaran order aktif per driver beserta Daftar Tolak.
type OfferStore interface {
	Put(ctx context.Context, offer Offer, ttl time.Duration) error
	List(ctx context.Context, driverID string) ([]Offer, error)
	Get(ctx context.Context, tripID, driverID string) (*Offer, bool, error)
	Delete(ctx context.Context, tripID, driverID string) error
	Decline(ctx context.Context, tripID, driverID string, ttl time.Duration) error
	HasDeclined(ctx context.Context, tripID, driverID string) (bool, error)
	ClearTrip(ctx context.Context, tripID string, driverIDs []string) error
}

// IdempotencyRecord menyimpan hasil request agar dapat diputar ulang.
type IdempotencyRecord struct {
	Key          string
	Endpoint     string
	UserID       string
	RequestHash  string
	StatusCode   int
	ResponseBody []byte
	CreatedAt    time.Time
}

// IdempotencyStore adalah port penyimpanan kunci idempotensi.
type IdempotencyStore interface {
	// Claim menyatakan hak memproses sebuah kunci. Mengembalikan false bila
	// kunci sudah pernah diklaim sebelumnya.
	Claim(ctx context.Context, record *IdempotencyRecord) (bool, error)
	Get(ctx context.Context, key string) (*IdempotencyRecord, error)
	// Save menyimpan hasil pemrosesan (status + body) untuk diputar ulang.
	Save(ctx context.Context, record *IdempotencyRecord) error
}

// EventType adalah jenis peristiwa realtime.
type EventType string

const (
	EventTripUpdated      EventType = "trip.updated"
	EventTripRequested    EventType = "trip.requested"
	EventTripOffer        EventType = "trip.offer"
	EventTripOfferExpired EventType = "trip.offer_expired"
	EventDriverLocation   EventType = "driver.location"
	EventDriverStatus     EventType = "driver.status"
	EventAnnouncement     EventType = "announcement.created"
	EventAdminAlert       EventType = "admin.alert"
)

// Event adalah pesan realtime yang dikirim melalui WebSocket.
type Event struct {
	Type   EventType `json:"type"`
	TripID string    `json:"trip_id,omitempty"`
	UserID string    `json:"user_id,omitempty"`
	Data   any       `json:"data,omitempty"`
	At     time.Time `json:"at"`
}

// EventPublisher mengirim peristiwa ke klien yang relevan.
type EventPublisher interface {
	PublishUser(ctx context.Context, userID string, event Event) error
	PublishTrip(ctx context.Context, tripID string, event Event) error
	PublishAdmins(ctx context.Context, event Event) error
}

// RateLimiter membatasi jumlah permintaan per kunci.
type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, remaining int, err error)
}

// RefreshTokenStore menyimpan refresh token yang masih berlaku agar dapat
// dicabut seketika saat logout, suspend akun, atau switch peran.
type RefreshTokenStore interface {
	Save(ctx context.Context, tokenID, userID string, ttl time.Duration) error
	UserID(ctx context.Context, tokenID string) (string, bool, error)
	Revoke(ctx context.Context, tokenID string) error
}
