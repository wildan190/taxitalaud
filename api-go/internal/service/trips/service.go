// Package trips mengatur estimasi tarif, pemesanan, dan siklus hidup perjalanan.
package trips

import (
	"context"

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
	// VoucherCode opsional: kode voucher diskon yang dipakai penumpang.
	VoucherCode string
	// CargoDescription, CargoRecipientName, dan CargoRecipientPhone wajib untuk
	// layanan antar paket (GoKirim).
	CargoDescription    string
	CargoRecipientName  string
	CargoRecipientPhone string
	// BoatType wajib untuk layanan charter laut.
	BoatType string
	// UsePoints menandai penumpang bersedia memakai poin bonus untuk memotong
	// harga (opt-in). Bila false, saldo poin tidak dikurangi.
	UsePoints bool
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

// VoucherPreview adalah hasil pemeriksaan kode voucher sebelum memesan.
type VoucherPreview struct {
	Code          string              `json:"code"`
	Description   string              `json:"description"`
	DiscountType  domain.DiscountType `json:"discount_type"`
	DiscountValue int64               `json:"discount_value"`
	DiscountIDR   int64               `json:"discount_idr"`
	TotalIDR      int64               `json:"total_idr"`
}

// Service mengatur alur perjalanan penumpang dan driver.
type Service struct {
	trips    domain.TripRepository
	pricing  domain.PricingRepository
	payments domain.PaymentSettingsRepository
	users    domain.UserRepository
	drivers  domain.DriverRepository
	vouchers domain.VoucherRepository
	wallets  domain.WalletRepository
	points   domain.PointRepository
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
	vouchers domain.VoucherRepository,
	wallets domain.WalletRepository,
	points domain.PointRepository,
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
		vouchers: vouchers, wallets: wallets, points: points, geofence: geo, dispatch: dispatcher, pub: pub,
		clock: clock, opts: opts, router: opts.Router,
	}
}
