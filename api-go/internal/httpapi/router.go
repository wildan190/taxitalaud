package httpapi

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"github.com/jetamp/taxi-talaud/api-go/docs"
	"github.com/jetamp/taxi-talaud/api-go/internal/config"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/firebaseid"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/middleware"
	"github.com/jetamp/taxi-talaud/api-go/internal/realtime"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/auth"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/drivers"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geocode"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geofence"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/payment"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/trips"
)

// Version adalah versi API yang dilaporkan pada endpoint kesehatan.
// Dapat ditimpa saat build melalui -ldflags "-X .../httpapi.Version=...".
var Version = "1.0.0"

const appName = "taxi-talaud-api"

// Deps memuat seluruh dependensi yang dibutuhkan lapisan HTTP.
type Deps struct {
	Config        *config.Config
	Logger        *slog.Logger
	DB            *sql.DB
	Redis         *redis.Client
	Hub           *realtime.Hub
	Auth          *auth.Service
	Firebase      firebaseid.Verifier
	Geofence      *geofence.Service
	Geocode       geocode.Geocoder
	Trips         *trips.Service
	Drivers       *drivers.Service
	Admin         *admin.Service
	Payments      *payment.Service
	POIs          domain.POIRepository
	Announcements domain.AnnouncementRepository
	Vouchers      domain.VoucherRepository
	Points        domain.PointRepository
	Devices       domain.DeviceTokenRepository
	Idempotency   domain.IdempotencyStore
	RateLimiter   domain.RateLimiter
	Verifier      middleware.TokenVerifier
}

// server memegang dependensi untuk seluruh handler.
type server struct {
	deps Deps
}

// New menyusun router HTTP lengkap beserta middleware dan rutenya.
func New(deps Deps) http.Handler {
	s := &server{deps: deps}
	cfg := deps.Config
	log := deps.Logger

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer(log))
	r.Use(middleware.Logger(log))
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.MaxBody(httpx.MaxBodyBytes))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, r, domain.ErrNotFound("endpoint"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, r, domain.ErrNotFound("endpoint"))
	})

	// Rute kesehatan. `/` disediakan sebagai alias agar healthcheck yang
	// memeriksa akar (mis. default Coolify/Traefik) tidak menerima 404 —
	// respons 404 membuat container dianggap sehat-gagal dan direstart.
	r.Get("/", s.healthz)
	r.Get("/healthz", s.healthz)
	r.Get("/readyz", s.readyz)

	if cfg.DocsEnabled {
		r.Group(func(r chi.Router) {
			if cfg.DocsProtected() {
				r.Use(middleware.DocsBasicAuth(cfg.DocsBasicUser, cfg.DocsBasicPass))
			}
			r.Get("/docs", s.scalarDocs)
			r.Get("/docs/openapi.yaml", s.openapiSpec)
		})
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.RateLimit(deps.RateLimiter, "api", cfg.RateLimitPerMinute, time.Minute, middleware.RateLimitByUser))

		// --- Endpoint publik ---
		// Batas ketat per alamat IP khusus endpoint autentikasi, untuk menahan
		// brute force (menebak kata sandi/OTP berulang kali).
		authLimit := middleware.RateLimit(deps.RateLimiter, "auth", cfg.AuthRateLimitPerMinute, time.Minute, middleware.RateLimitByIP)

		r.With(authLimit).Post("/auth/login", s.login)
		r.With(authLimit).Post("/auth/register", s.register)
		r.With(authLimit).Post("/auth/google", s.googleLogin)
		r.With(authLimit).Post("/auth/refresh", s.refresh)
		r.With(middleware.RateLimit(deps.RateLimiter, "otp", 10, time.Minute, middleware.RateLimitByIP)).
			Post("/auth/otp/request", s.requestOTP)
		r.With(authLimit).Post("/auth/otp/verify", s.verifyOTP)
		r.Get("/geofence/talaud", s.publicGeofence)
		r.Get("/pois", s.listPOIs)

		// --- Webhook penyedia pembayaran (tanpa autentikasi JWT) ---
		// Notifikasi Midtrans tidak membawa token pengguna; keasliannya
		// diverifikasi melalui signature_key. Batas body yang lebih ketat
		// dipasang sebagai pengaman tambahan pada endpoint publik ini.
		r.With(middleware.MaxBody(webhookBodyLimit)).
			Post("/webhooks/midtrans", s.midtransWebhook)

		// --- Endpoint terautentikasi (semua peran) ---
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(deps.Verifier))
			r.Use(middleware.Idempotency(deps.Idempotency, log))

			r.Get("/auth/me", s.me)
			r.Post("/auth/switch-role", s.switchRole)
			r.Post("/auth/logout", s.logout)
			r.Get("/announcements", s.listAnnouncements)

			// Registrasi token perangkat FCM (semua peran) untuk notifikasi push.
			r.Post("/devices", s.registerDevice)
			r.Delete("/devices", s.unregisterDevice)

			// Geocoding alamat (semua peran): pengguna memilih lokasi lewat
			// alamat, bukan mengisi koordinat.
			r.Get("/geo/search", s.geoSearch)
			r.Get("/geo/reverse", s.geoReverse)
			r.Get("/geo/route", s.geoRoute)

			r.Get("/trips/{tripId}", s.getTrip)
			r.Get("/trips/{tripId}/route", s.tripRoute)
			r.Post("/trips/{tripId}/cancel", s.cancelTrip)

			realtime.NewHandler(deps.Hub, cfg.CORSAllowedOrigins, log).Mount(r)

			// --- Penumpang ---
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(domain.RolePassenger))
				r.Post("/trips/estimate", s.estimateTrip)
				r.Post("/trips/voucher/preview", s.previewVoucher)
				r.Post("/trips", s.createTrip)
				r.Get("/trips/history", s.tripHistory)
				r.Post("/trips/{tripId}/rating", s.rateTrip)
				r.Post("/trips/{tripId}/payment/intent", s.createPaymentIntent)
				// Dompet saldo: saldo, riwayat top-up, dan top-up via Midtrans.
				r.Get("/wallet", s.walletSummary)
				r.Get("/wallet/topups", s.listWalletTopUps)
				r.Post("/wallet/topups", s.createTopUpIntent)
				r.Get("/wallet/topups/{topUpId}", s.getTopUp)
				// Poin bonus: saldo dan riwayat mutasi.
				r.Get("/wallet/points", s.pointsSummary)
				r.Get("/wallet/points/history", s.listPointsHistory)
			})

			// --- Driver ---
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(domain.RoleDriver))
				r.Get("/driver/me", s.driverMe)
				r.Post("/driver/status", s.driverStatus)
				r.Post("/driver/location", s.driverLocation)
				r.Get("/driver/offers", s.driverOffers)
				r.Post("/driver/offers/{tripId}/accept", s.driverAccept)
				r.Post("/driver/offers/{tripId}/reject", s.driverReject)
				r.Get("/driver/earnings", s.driverEarnings)
				r.Get("/driver/trips/history", s.driverTripHistory)
				r.Post("/trips/{tripId}/status", s.updateTripStatus)
			})

			// --- Admin ---
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireRole(domain.RoleAdmin))
				r.Get("/admin/stats", s.adminStats)
				r.Get("/admin/drivers", s.adminDrivers)
				r.Get("/admin/drivers/{driverId}", s.adminDriverDetail)
				r.Post("/admin/drivers/{driverId}/verify", s.adminVerifyDriver)
				r.Post("/admin/users", s.adminCreateUser)
				r.Get("/admin/pricing", s.adminPricing)
				r.Put("/admin/pricing", s.adminUpdatePricing)
				r.Get("/admin/payment", s.adminPaymentSettings)
				r.Put("/admin/payment", s.adminUpdatePaymentSettings)
				r.Get("/admin/geofence", s.adminGeofence)
				r.Put("/admin/geofence", s.adminSaveGeofence)
				r.Get("/admin/monitoring/trips", s.adminMonitoring)
				r.Get("/admin/trips", s.adminTrips)
				r.Get("/admin/audit", s.adminAudit)
				r.Get("/admin/announcements", s.adminAnnouncements)
				r.Post("/admin/announcements", s.adminCreateAnnouncement)
				r.Get("/admin/pois", s.adminPOIs)
				r.Post("/admin/pois", s.adminCreatePOI)
				r.Put("/admin/pois/{poiId}", s.adminUpdatePOI)
				r.Delete("/admin/pois/{poiId}", s.adminDeletePOI)
				r.Get("/admin/vouchers", s.adminVouchers)
				r.Post("/admin/vouchers", s.adminCreateVoucher)
				r.Put("/admin/vouchers/{voucherId}", s.adminUpdateVoucher)
				r.Delete("/admin/vouchers/{voucherId}", s.adminDeleteVoucher)
				r.Get("/admin/topups", s.adminTopUps)
			})
		})
	})

	return r
}

// openapiSpec melayani berkas OpenAPI mentah.
func (s *server) openapiSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(docs.OpenAPISpec)
}

const scalarHTML = `<!doctype html>
<html lang="id">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Taxi Talaud API</title>
  </head>
  <body>
    <script id="api-reference" data-url="/docs/openapi.yaml"></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>
`

// scalarDocs melayani UI dokumentasi interaktif Scalar.
func (s *server) scalarDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(scalarHTML))
}
