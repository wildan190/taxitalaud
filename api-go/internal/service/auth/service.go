package auth

import (
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Options menampung parameter layanan autentikasi.
type Options struct {
	BcryptCost     int
	OTPTTL         time.Duration
	OTPMaxAttempts int
	// ExposeDevOTP mengizinkan kode OTP ikut dikembalikan pada response.
	// Hanya aktif di luar produksi agar pengujian tidak perlu gerbang SMS.
	ExposeDevOTP bool
}

// Session adalah hasil autentikasi yang siap dikirim ke klien.
type Session struct {
	User         domain.AuthUser
	Tokens       TokenPair
	DriverStatus *domain.DriverStatus
}

// Me adalah profil lengkap akun yang sedang login.
type Me struct {
	User   domain.AuthUser
	Email  string
	Phone  string
	Status domain.UserStatus
	Driver *domain.Driver
}

// OTPRequest adalah hasil permintaan kode OTP.
type OTPRequest struct {
	ExpiresAt time.Time
	DevCode   string
}

// RegisterDriverInput adalah data kendaraan saat pengguna mendaftar sebagai driver.
type RegisterDriverInput struct {
	LicenseNumber    string
	VehicleType      domain.VehicleType
	VehiclePlate     string
	VehicleBrand     string
	VehicleColor     string
	CanServeDelivery bool
}

// RegisterInput adalah payload pendaftaran akun dari aplikasi client.
// Role kosong dianggap PASSENGER.
type RegisterInput struct {
	FullName string
	Email    string
	Phone    string
	Password string
	Role     domain.Role
	Driver   *RegisterDriverInput
}

// Service menangani seluruh alur autentikasi.
type Service struct {
	users   domain.UserRepository
	drivers domain.DriverRepository
	otps    domain.OTPRepository
	refresh domain.RefreshTokenStore
	tokens  *TokenManager
	clock   domain.Clock
	opts    Options
}

// NewService membuat layanan autentikasi baru.
func NewService(
	users domain.UserRepository,
	drivers domain.DriverRepository,
	otps domain.OTPRepository,
	refresh domain.RefreshTokenStore,
	tokens *TokenManager,
	clock domain.Clock,
	opts Options,
) *Service {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	if opts.BcryptCost < bcrypt.MinCost || opts.BcryptCost > bcrypt.MaxCost {
		opts.BcryptCost = bcrypt.DefaultCost
	}
	if opts.OTPTTL <= 0 {
		opts.OTPTTL = 5 * time.Minute
	}
	if opts.OTPMaxAttempts <= 0 {
		opts.OTPMaxAttempts = 5
	}
	return &Service{
		users: users, drivers: drivers, otps: otps, refresh: refresh,
		tokens: tokens, clock: clock, opts: opts,
	}
}

// HashPassword meng-hash kata sandi memakai bcrypt.
func (s *Service) HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), s.opts.BcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash kata sandi: %w", err)
	}
	return string(hashed), nil
}
