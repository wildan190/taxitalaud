// Package config memuat konfigurasi dari environment dengan prinsip fail-fast:
// server menolak start bila variabel wajib tidak tersedia.
package config

import (
	"fmt"
	"strings"
	"time"
)

// Environment adalah mode berjalannya aplikasi.
type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
	EnvProduction  Environment = "production"
)

// IsProduction melaporkan apakah aplikasi berjalan di mode produksi.
func (e Environment) IsProduction() bool { return e == EnvProduction }

// Config menampung seluruh konfigurasi runtime.
type Config struct {
	AppEnv   Environment
	HTTPAddr string
	LogLevel string

	JWTSecret       string
	JWTIssuer       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	BcryptCost      int

	DBDSN             string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	CORSAllowedOrigins []string
	RateLimitPerMinute int
	// Batas laju ketat khusus endpoint autentikasi (login/refresh/verifikasi OTP)
	// per alamat IP, untuk meredam serangan brute force.
	AuthRateLimitPerMinute int

	DispatchSearchRadiusKM float64
	DispatchMaxRadiusKM    float64
	DispatchOfferTTL       time.Duration
	DispatchMaxCandidates  int
	DriverHeartbeatTTL     time.Duration

	RoadFactor      float64
	AverageSpeedKMH float64

	// Perutean jalan berbasis OSRM untuk jarak/durasi yang lebih akurat.
	RoutingEnabled bool
	OSRMBaseURL    string

	// Geocoding alamat berbasis OpenStreetMap Nominatim (gratis, tanpa API key).
	GeocodeBaseURL string

	// Google Maps Platform (opsional). Bila GoogleMapsAPIKey / GoogleRoutesAPIKey
	// diisi, perutean memakai Google Routes API dan geocoding memakai Google
	// Geocoding API; bila kosong, OSRM/Nominatim dipakai sebagai cadangan.
	GoogleMapsEnabled  bool
	GoogleMapsAPIKey   string
	GoogleRoutesAPIKey string

	// FirebaseProjectID dipakai memverifikasi ID token Firebase Authentication
	// (login Google penumpang): klaim `aud` token harus sama dengan project ID
	// ini dan tanda tangannya dicocokkan dengan kunci publik Google.
	FirebaseProjectID string

	DocsEnabled   bool
	DocsBasicUser string
	DocsBasicPass string

	OTPTTL         time.Duration
	OTPMaxAttempts int

	// Midtrans (opsional). Kredensial di sini dipakai sebagai cadangan saat
	// kredensial yang disimpan admin pada database masih kosong.
	MidtransServerKey    string
	MidtransClientKey    string
	MidtransIsProduction bool

	// FCM (opsional). Kredensial service account Google untuk notifikasi push.
	// Bila kosong, pengiriman push dinonaktifkan tanpa mengganggu API.
	FCMProjectID             string
	FCMClientEmail           string
	FCMServerCredentialsJSON string
	FCMServerCredentialsFile string

	// Bootstrap akun ADMIN pertama (opsional). Bila diisi dan akun dengan email
	// tersebut belum ada, server membuatnya otomatis saat startup. Berguna untuk
	// deploy baru agar panel admin dapat langsung dipakai.
	AdminEmail    string
	AdminPassword string
	AdminPhone    string
	AdminName     string
}

// Load membaca environment dan memvalidasi variabel wajib.
func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:   Environment(strings.ToLower(getString("APP_ENV", string(EnvDevelopment)))),
		HTTPAddr: getString("HTTP_ADDR", ":8080"),
		LogLevel: getString("LOG_LEVEL", "info"),

		JWTSecret: getString("JWT_SECRET", ""),
		JWTIssuer: getString("JWT_ISSUER", "taxi-talaud"),

		DBDSN: getString("DB_DSN", ""),

		RedisAddr:     getString("REDIS_ADDR", ""),
		RedisPassword: getString("REDIS_PASSWORD", ""),
	}

	var err error
	if cfg.AccessTokenTTL, err = getDuration("ACCESS_TOKEN_TTL", 30*time.Minute); err != nil {
		return nil, err
	}
	if cfg.RefreshTokenTTL, err = getDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour); err != nil {
		return nil, err
	}
	if cfg.DBConnMaxLifetime, err = getDuration("DB_CONN_MAX_LIFETIME", time.Hour); err != nil {
		return nil, err
	}
	if cfg.DispatchOfferTTL, err = getDuration("DISPATCH_OFFER_TTL", 45*time.Second); err != nil {
		return nil, err
	}
	if cfg.DriverHeartbeatTTL, err = getDuration("DRIVER_HEARTBEAT_TTL", 2*time.Minute); err != nil {
		return nil, err
	}
	if cfg.OTPTTL, err = getDuration("OTP_TTL", 5*time.Minute); err != nil {
		return nil, err
	}

	if cfg.BcryptCost, err = getInt("BCRYPT_COST", 12); err != nil {
		return nil, err
	}
	if cfg.DBMaxOpenConns, err = getInt("DB_MAX_OPEN_CONNS", 25); err != nil {
		return nil, err
	}
	if cfg.DBMaxIdleConns, err = getInt("DB_MAX_IDLE_CONNS", 10); err != nil {
		return nil, err
	}
	if cfg.RedisDB, err = getInt("REDIS_DB", 0); err != nil {
		return nil, err
	}
	if cfg.RateLimitPerMinute, err = getInt("RATE_LIMIT_PER_MINUTE", 240); err != nil {
		return nil, err
	}
	if cfg.AuthRateLimitPerMinute, err = getInt("AUTH_RATE_LIMIT_PER_MINUTE", 10); err != nil {
		return nil, err
	}
	if cfg.DispatchMaxCandidates, err = getInt("DISPATCH_MAX_CANDIDATES", 5); err != nil {
		return nil, err
	}
	if cfg.OTPMaxAttempts, err = getInt("OTP_MAX_ATTEMPTS", 5); err != nil {
		return nil, err
	}
	if cfg.DispatchSearchRadiusKM, err = getFloat("DISPATCH_SEARCH_RADIUS_KM", 8); err != nil {
		return nil, err
	}
	if cfg.DispatchMaxRadiusKM, err = getFloat("DISPATCH_MAX_RADIUS_KM", 20); err != nil {
		return nil, err
	}
	if cfg.RoadFactor, err = getFloat("ROAD_FACTOR", 1.35); err != nil {
		return nil, err
	}
	if cfg.AverageSpeedKMH, err = getFloat("AVERAGE_SPEED_KMH", 28); err != nil {
		return nil, err
	}

	// Perutean OSRM (gratis, tanpa API key). Default memakai server demo publik;
	// arahkan ke instance sendiri lewat OSRM_BASE_URL bila perlu.
	cfg.RoutingEnabled = getBool("ROUTING_ENABLED", true)
	cfg.OSRMBaseURL = getString("OSRM_BASE_URL", "https://router.project-osrm.org")

	// Geocoding alamat Nominatim (gratis). Arahkan ke instance sendiri lewat
	// GEOCODE_BASE_URL bila perlu.
	cfg.GeocodeBaseURL = getString("GEOCODE_BASE_URL", "https://nominatim.openstreetmap.org")

	// Google Maps Platform (opsional). Bila API key tersedia, perutean dan
	// geocoding memakai Google; bila tidak, OSRM/Nominatim tetap dipakai.
	// Kunci dibaca dari environment (GOOGLE_MAPS_API_KEY / GOOGLE_ROUTES_API_KEY);
	// tidak ada nilai bawaan agar kunci tidak tertanam di dalam kode.
	cfg.GoogleMapsEnabled = getBool("GOOGLE_MAPS_ENABLED", true)
	cfg.GoogleMapsAPIKey = getString("GOOGLE_MAPS_API_KEY", "")
	cfg.GoogleRoutesAPIKey = getString("GOOGLE_ROUTES_API_KEY", "")

	// Proyek Firebase untuk verifikasi ID token Firebase Auth penumpang. Bila
	// kosong, endpoint /auth/google dinonaktifkan (menolak dengan pesan jelas).
	cfg.FirebaseProjectID = getString("FIREBASE_PROJECT_ID", "")

	cfg.CORSAllowedOrigins = getStringSlice("CORS_ALLOWED_ORIGINS",
		[]string{"http://localhost:3000", "http://localhost:8081"})
	cfg.DocsBasicUser = getString("DOCS_BASIC_USER", "")
	cfg.DocsBasicPass = getString("DOCS_BASIC_PASS", "")

	docsDefault := cfg.AppEnv != EnvProduction
	cfg.DocsEnabled = getBool("DOCS_ENABLED", docsDefault)

	// Midtrans (opsional): kredensial cadangan bila admin belum mengisinya di
	// database. MIDTRANS_IS_PRODUCTION memilih host Snap (sandbox/produksi).
	cfg.MidtransServerKey = getString("MIDTRANS_SERVER_KEY", "")
	cfg.MidtransClientKey = getString("MIDTRANS_CLIENT_KEY", "")
	cfg.MidtransIsProduction = getBool("MIDTRANS_IS_PRODUCTION", false)

	// FCM (opsional): kredensial service account Google untuk notifikasi push.
	// Boleh diberikan sebagai JSON mentah (FCM_CREDENTIALS_JSON) atau sebagai
	// path berkas (FCM_CREDENTIALS_FILE).
	cfg.FCMProjectID = getString("FCM_PROJECT_ID", "")
	cfg.FCMClientEmail = getString("FCM_CLIENT_EMAIL", "")
	cfg.FCMServerCredentialsJSON = getString("FCM_CREDENTIALS_JSON", "")
	cfg.FCMServerCredentialsFile = getString("FCM_CREDENTIALS_FILE", "")

	cfg.AdminEmail = getString("ADMIN_EMAIL", "")
	cfg.AdminPassword = getString("ADMIN_PASSWORD", "")
	cfg.AdminPhone = getString("ADMIN_PHONE", "")
	cfg.AdminName = getString("ADMIN_NAME", "Administrator")

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate menolak konfigurasi yang tidak aman atau tidak lengkap.
func (c *Config) Validate() error {
	var missing []string

	if strings.TrimSpace(c.JWTSecret) == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if strings.TrimSpace(c.DBDSN) == "" {
		missing = append(missing, "DB_DSN")
	}
	if strings.TrimSpace(c.RedisAddr) == "" {
		missing = append(missing, "REDIS_ADDR")
	}
	if len(missing) > 0 {
		return fmt.Errorf("konfigurasi wajib belum diisi: %s", strings.Join(missing, ", "))
	}

	if len(c.JWTSecret) < 16 {
		return fmt.Errorf("JWT_SECRET minimal 16 karakter")
	}
	if c.JWTSecret == "changeme" || c.JWTSecret == "ganti-dengan-secret-acak-min-32-karakter" {
		return fmt.Errorf("JWT_SECRET masih memakai nilai contoh, ganti dengan secret acak")
	}
	switch c.AppEnv {
	case EnvDevelopment, EnvStaging, EnvProduction:
	default:
		return fmt.Errorf("APP_ENV %q tidak dikenal (development|staging|production)", c.AppEnv)
	}
	if c.OTPMaxAttempts <= 0 {
		return fmt.Errorf("OTP_MAX_ATTEMPTS harus lebih besar dari nol")
	}
	if c.AuthRateLimitPerMinute <= 0 {
		return fmt.Errorf("AUTH_RATE_LIMIT_PER_MINUTE harus lebih besar dari nol")
	}
	if c.DispatchMaxCandidates <= 0 {
		return fmt.Errorf("DISPATCH_MAX_CANDIDATES harus lebih besar dari nol")
	}
	if c.RoadFactor < 1 {
		return fmt.Errorf("ROAD_FACTOR minimal 1.0")
	}
	if c.AdminEmail != "" && len(c.AdminPassword) < 8 {
		return fmt.Errorf("ADMIN_PASSWORD minimal 8 karakter bila ADMIN_EMAIL diisi")
	}
	return nil
}

// DocsProtected melaporkan apakah /docs perlu basic auth.
func (c *Config) DocsProtected() bool {
	return c.DocsBasicUser != "" && c.DocsBasicPass != ""
}
