// Package main adalah titik masuk server API Taxi Talaud. Seluruh dependensi
// dirakit di sini (config -> logger -> PostgreSQL -> Redis -> repositori ->
// layanan -> router HTTP), lalu server dijalankan dengan graceful shutdown.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/config"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/httpapi"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/firebaseid"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/logger"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/postgres"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/redisx"
	"github.com/jetamp/taxi-talaud/api-go/internal/realtime"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/auth"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/dispatch"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/drivers"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geocode"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/geofence"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/payment"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/push"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/routing"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/trips"
	"github.com/jetamp/taxi-talaud/api-go/migrations"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server berhenti dengan kesalahan", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.LogLevel, cfg.AppEnv.IsProduction())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// --- Infrastruktur ---
	db, err := postgres.Open(ctx, postgres.Options{
		DSN:             cfg.DBDSN,
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxLifetime: cfg.DBConnMaxLifetime,
	}, log)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := postgres.Migrate(ctx, db, migrations.Files, log); err != nil {
		return err
	}

	rdb, err := redisx.Open(ctx, redisx.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}, log)
	if err != nil {
		return err
	}
	defer func() { _ = rdb.Close() }()

	// --- Repositori ---
	users := postgres.NewUserRepository(db)
	driverRepo := postgres.NewDriverRepository(db)
	tripRepo := postgres.NewTripRepository(db)
	pricingRepo := postgres.NewPricingRepository(db)
	paymentRepo := postgres.NewPaymentSettingsRepository(db)
	geofenceRepo := postgres.NewGeofenceRepository(db)
	poiRepo := postgres.NewPOIRepository(db)
	otpRepo := postgres.NewOTPRepository(db)
	announcementRepo := postgres.NewAnnouncementRepository(db)
	voucherRepo := postgres.NewVoucherRepository(db)
	walletRepo := postgres.NewWalletRepository(db)
	topUpRepo := postgres.NewTopUpRepository(db)
	pointRepo := postgres.NewPointRepository(db)
	auditRepo := postgres.NewAuditRepository(db)
	idempotencyStore := postgres.NewIdempotencyStore(db)
	deviceTokens := postgres.NewDeviceTokenStore(db)

	// Bootstrap akun ADMIN pertama bila dikonfigurasi melalui env. Kegagalan di
	// sini tidak boleh menghentikan server: biarkan API tetap melayani agar
	// Coolify tidak me-restart berulang (crash loop). Admin tetap dapat dibuat
	// manual lewat panel admin bila perlu.
	if err := bootstrapAdmin(ctx, cfg, users, log); err != nil {
		log.Warn("bootstrap akun admin gagal (diabaikan agar server tetap berjalan)", "error", err)
	}

	// --- Port Redis & realtime ---
	clock := domain.SystemClock{}
	geoIndex := redisx.NewGeoIndex(rdb)
	lockStore := redisx.NewLockStore(rdb)
	offerStore := redisx.NewOfferStore(rdb, clock)
	refreshStore := redisx.NewRefreshStore(rdb)
	rateLimiter := redisx.NewRateLimiter(rdb)

	hub := realtime.NewHub(log)
	defer hub.Close()

	// Notifikasi push FCM: opsional. Bila kredensial service account tersedia,
	// sender aktif dan publisher membungkus hub untuk mengirim push di samping
	// event WebSocket; jika tidak, sender menjadi no-op.
	pushSender := buildPushSender(cfg, deviceTokens, log)
	publisher := push.NewPublisher(hub, pushSender, log)

	// --- Layanan aplikasi ---
	tokenManager := auth.NewTokenManager(
		cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL, cfg.RefreshTokenTTL, clock,
	)

	authService := auth.NewService(users, driverRepo, otpRepo, refreshStore, tokenManager, clock, auth.Options{
		BcryptCost:     cfg.BcryptCost,
		OTPTTL:         cfg.OTPTTL,
		OTPMaxAttempts: cfg.OTPMaxAttempts,
		ExposeDevOTP:   !cfg.AppEnv.IsProduction(),
	})

	// Verifikasi ID token Firebase Auth penumpang (login/daftar dengan Google).
	firebaseVerifier := firebaseid.New(cfg.FirebaseProjectID, nil)
	if strings.TrimSpace(cfg.FirebaseProjectID) == "" {
		log.Warn("FIREBASE_PROJECT_ID belum diisi; login dengan Google dinonaktifkan")
	}

	geofenceService := geofence.New(geofenceRepo, clock, 0)

	// Geocoding alamat: Google Maps dipakai lebih dahulu bila API key tersedia,
	// lalu jatuh ke Nominatim (gratis) sebagai cadangan agar layanan tetap hidup
	// meski kuota Google habis. Pengguna tetap hanya mengetik alamat, bukan
	// koordinat.
	nominatim := geocode.New(cfg.GeocodeBaseURL, "taxi-talaud-api", log)
	var geocoder geocode.Geocoder = nominatim
	if cfg.GoogleMapsEnabled && strings.TrimSpace(cfg.GoogleMapsAPIKey) != "" {
		geocoder = geocode.NewChain(geocode.NewGoogle(cfg.GoogleMapsAPIKey, log), nominatim, log)
		log.Info("geocoding memakai Google Maps dengan cadangan Nominatim")
	}

	dispatchService := dispatch.New(tripRepo, geoIndex, offerStore, lockStore, publisher, clock, dispatch.Options{
		SearchRadiusKM: cfg.DispatchSearchRadiusKM,
		MaxRadiusKM:    cfg.DispatchMaxRadiusKM,
		MaxCandidates:  cfg.DispatchMaxCandidates,
		OfferTTL:       cfg.DispatchOfferTTL,
	})

	// Perutean jalan: Google Routes dipakai lebih dahulu bila API key tersedia,
	// lalu jatuh ke OSRM (gratis). Bila keduanya tidak aktif, layanan trips
	// memakai perkiraan garis lurus × road factor.
	var router trips.Router
	if cfg.RoutingEnabled {
		osrm := routing.NewOSRM(cfg.OSRMBaseURL, log)
		if cfg.GoogleMapsEnabled && strings.TrimSpace(cfg.GoogleRoutesAPIKey) != "" {
			router = routing.NewChain(routing.NewGoogleRoutes(cfg.GoogleRoutesAPIKey, log), osrm, log)
			log.Info("perutean memakai Google Routes dengan cadangan OSRM")
		} else {
			router = osrm
		}
	}

	tripsService := trips.New(tripRepo, pricingRepo, paymentRepo, users, driverRepo, voucherRepo, walletRepo, pointRepo, geofenceService, dispatchService, publisher, clock, trips.Options{
		RoadFactor:      cfg.RoadFactor,
		AverageSpeedKMH: cfg.AverageSpeedKMH,
		Router:          router,
	})

	driversService := drivers.New(driverRepo, tripRepo, geoIndex, offerStore, dispatchService, geofenceService, publisher, clock, drivers.Options{
		HeartbeatTTL: cfg.DriverHeartbeatTTL,
	})

	adminService := admin.New(users, driverRepo, tripRepo, pricingRepo, paymentRepo, geofenceService, announcementRepo, poiRepo, voucherRepo, auditRepo, geoIndex, publisher, clock, log, admin.Options{
		BcryptCost: cfg.BcryptCost,
	})

	// Layanan pembayaran Midtrans: kredensial dari environment dipakai sebagai
	// cadangan saat kredensial yang diisi admin pada database masih kosong.
	paymentService := payment.New(tripRepo, paymentRepo, topUpRepo, walletRepo, users, payment.Options{
		ServerKey:    cfg.MidtransServerKey,
		ClientKey:    cfg.MidtransClientKey,
		IsProduction: cfg.MidtransIsProduction,
		Logger:       log,
		Clock:        clock,
	})

	// --- Lapisan HTTP ---
	handler := httpapi.New(httpapi.Deps{
		Config:        cfg,
		Logger:        log,
		DB:            db,
		Redis:         rdb,
		Hub:           hub,
		Auth:          authService,
		Firebase:      firebaseVerifier,
		Geofence:      geofenceService,
		Geocode:       geocoder,
		Trips:         tripsService,
		Drivers:       driversService,
		Admin:         adminService,
		Payments:      paymentService,
		POIs:          poiRepo,
		Announcements: announcementRepo,
		Vouchers:      voucherRepo,
		Points:        pointRepo,
		Devices:       deviceTokens,
		Idempotency:   idempotencyStore,
		RateLimiter:   rateLimiter,
		Verifier:      tokenManager,
	})

	// Batas waktu baca/tulis menahan klien lambat (slowloris) yang menggantung
	// koneksi sebagai bagian serangan DoS. Aman untuk WebSocket: setelah upgrade,
	// gorilla/websocket memanggil SetDeadline(kosong) sehingga tenggat HTTP
	// dihapus dan koneksi realtime dikelola hub sendiri.
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("server API berjalan", "addr", cfg.HTTPAddr, "env", string(cfg.AppEnv), "version", httpapi.Version)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info("sinyal berhenti diterima, menghentikan server dengan rapi")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	log.Info("server berhenti")
	return nil
}

// buildPushSender merakit pengirim notifikasi push FCM dari konfigurasi. Bila
// kredensial tidak tersedia atau cacat, dikembalikan sender nonaktif (no-op)
// agar server tetap berjalan tanpa fitur push.
func buildPushSender(cfg *config.Config, tokens domain.DeviceTokenRepository, log *slog.Logger) domain.PushSender {
	credsJSON := strings.TrimSpace(cfg.FCMServerCredentialsJSON)
	if credsJSON == "" {
		path := strings.TrimSpace(cfg.FCMServerCredentialsFile)
		if path != "" {
			content, err := os.ReadFile(path)
			if err != nil {
				log.Warn("baca kredensial FCM gagal, notifikasi push dinonaktifkan", "error", err, "file", path)
				return push.NewDisabled(log)
			}
			credsJSON = string(content)
		}
	}
	if credsJSON == "" {
		log.Info("kredensial FCM tidak dikonfigurasi, notifikasi push dinonaktifkan")
		return push.NewDisabled(log)
	}

	var creds struct {
		ProjectID   string `json:"project_id"`
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
	}
	if err := json.Unmarshal([]byte(credsJSON), &creds); err != nil {
		log.Warn("urai kredensial FCM gagal, notifikasi push dinonaktifkan", "error", err)
		return push.NewDisabled(log)
	}

	projectID := creds.ProjectID
	if strings.TrimSpace(projectID) == "" {
		projectID = cfg.FCMProjectID
	}
	clientEmail := creds.ClientEmail
	if strings.TrimSpace(clientEmail) == "" {
		clientEmail = cfg.FCMClientEmail
	}

	sender, err := push.New(push.Options{
		ProjectID:     projectID,
		ClientEmail:   clientEmail,
		PrivateKeyPEM: creds.PrivateKey,
	}, tokens, log)
	if err != nil {
		log.Warn("inisialisasi pengirim push FCM gagal, notifikasi push dinonaktifkan", "error", err)
		return push.NewDisabled(log)
	}
	log.Info("notifikasi push FCM aktif", "project_id", projectID)
	return sender
}

// bootstrapAdmin memastikan akun ADMIN pertama tersedia agar panel admin dapat
// dipakai pada deploy baru. Fungsi ini idempoten: bila ADMIN_EMAIL kosong atau
// akun dengan email tersebut sudah ada, tidak ada yang diubah.
func bootstrapAdmin(ctx context.Context, cfg *config.Config, users domain.UserRepository, log *slog.Logger) error {
	email := strings.TrimSpace(cfg.AdminEmail)
	if email == "" {
		return nil
	}

	// Idempoten: lewati bila akun dengan email ini sudah ada.
	if _, err := users.ByLogin(ctx, email); err == nil {
		log.Info("bootstrap admin dilewati: akun sudah ada", "email", email)
		return nil
	} else if domain.AsAPIError(err).Code != domain.CodeNotFound {
		return fmt.Errorf("memeriksa akun admin: %w", err)
	}

	// Kolom `phone` juga unik. Bila nomor yang dikonfigurasi sudah dipakai akun
	// lain (mis. hasil registrasi atau seed), jangan sampai INSERT melanggar
	// unique constraint — hal itu membuat server exit(1) dan crash loop di
	// Coolify. Dalam kasus itu akun admin tetap dibuat, namun tanpa nomor, agar
	// email yang dikonfigurasi tetap dapat dipakai untuk login.
	phone := strings.TrimSpace(cfg.AdminPhone)
	if phone != "" {
		if _, err := users.ByLogin(ctx, phone); err == nil {
			log.Warn("bootstrap admin: nomor sudah dipakai akun lain, admin dibuat tanpa nomor", "phone", phone)
			phone = ""
		} else if domain.AsAPIError(err).Code != domain.CodeNotFound {
			return fmt.Errorf("memeriksa nomor admin: %w", err)
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), cfg.BcryptCost)
	if err != nil {
		return fmt.Errorf("mengenkripsi kata sandi admin: %w", err)
	}

	user := &domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		FullName:     cfg.AdminName,
		Roles:        []domain.Role{domain.RoleAdmin},
		ActiveRole:   domain.RoleAdmin,
		Status:       domain.UserStatusActive,
	}
	if err := users.Create(ctx, user); err != nil {
		return fmt.Errorf("membuat akun admin: %w", err)
	}
	log.Info("akun admin awal dibuat", "email", email)
	return nil
}
