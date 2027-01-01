package auth

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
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

// Login memverifikasi kata sandi dan membuat sesi baru.
func (s *Service) Login(ctx context.Context, login, password string, requested *domain.Role) (Session, error) {
	login = strings.TrimSpace(login)
	if login == "" || password == "" {
		return Session{}, domain.ErrValidation("login dan kata sandi wajib diisi")
	}

	user, err := s.users.ByLogin(ctx, login)
	if err != nil {
		if domain.IsAPIError(err) && domain.AsAPIError(err).Code == domain.CodeNotFound {
			return Session{}, domain.ErrInvalidCredentials()
		}
		return Session{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return Session{}, domain.ErrInvalidCredentials()
	}
	if !user.IsActive() {
		return Session{}, domain.ErrForbidden("akun sedang tidak aktif").WithDetail("status", user.Status)
	}

	activeRole, err := s.chooseRole(ctx, user, requested)
	if err != nil {
		return Session{}, err
	}
	if activeRole != user.ActiveRole {
		if err := s.users.UpdateActiveRole(ctx, user.ID, activeRole); err != nil {
			return Session{}, err
		}
		user.ActiveRole = activeRole
	}
	return s.issue(ctx, *user)
}

// RequestOTP membuat dan menyimpan kode OTP untuk sebuah nomor telepon.
func (s *Service) RequestOTP(ctx context.Context, phone string) (OTPRequest, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return OTPRequest{}, domain.ErrValidation("nomor telepon wajib diisi")
	}

	code, err := randomCode(6)
	if err != nil {
		return OTPRequest{}, err
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(code), s.opts.BcryptCost)
	if err != nil {
		return OTPRequest{}, fmt.Errorf("hash otp: %w", err)
	}

	expiresAt := s.clock.Now().Add(s.opts.OTPTTL)
	record := &domain.OTPCode{
		ID:        uuid.NewString(),
		Phone:     phone,
		CodeHash:  string(hashed),
		ExpiresAt: expiresAt,
	}
	if err := s.otps.Create(ctx, record); err != nil {
		return OTPRequest{}, err
	}

	result := OTPRequest{ExpiresAt: expiresAt}
	if s.opts.ExposeDevOTP {
		result.DevCode = code
	}
	return result, nil
}

// VerifyOTP menukar kode OTP dengan sesi. Nomor yang belum terdaftar otomatis
// dibuatkan akun penumpang agar pendaftaran tetap satu langkah.
func (s *Service) VerifyOTP(ctx context.Context, phone, code string) (Session, error) {
	phone = strings.TrimSpace(phone)
	code = strings.TrimSpace(code)
	if phone == "" || code == "" {
		return Session{}, domain.ErrValidation("nomor telepon dan kode OTP wajib diisi")
	}

	record, err := s.otps.LatestActive(ctx, phone)
	if err != nil {
		return Session{}, err
	}
	if record == nil {
		return Session{}, domain.ErrUnauthorized("kode OTP tidak ditemukan atau sudah kedaluwarsa")
	}
	if record.Attempts >= s.opts.OTPMaxAttempts {
		return Session{}, domain.ErrUnauthorized("percobaan kode OTP sudah melebihi batas")
	}
	if bcrypt.CompareHashAndPassword([]byte(record.CodeHash), []byte(code)) != nil {
		if err := s.otps.IncrementAttempts(ctx, record.ID); err != nil {
			return Session{}, err
		}
		return Session{}, domain.ErrUnauthorized("kode OTP salah")
	}
	if err := s.otps.Consume(ctx, record.ID, s.clock.Now()); err != nil {
		return Session{}, err
	}

	user, err := s.users.ByLogin(ctx, phone)
	if err != nil {
		apiErr := domain.AsAPIError(err)
		if apiErr.Code != domain.CodeNotFound {
			return Session{}, err
		}
		user, err = s.registerByPhone(ctx, phone)
		if err != nil {
			return Session{}, err
		}
	}
	if !user.IsActive() {
		return Session{}, domain.ErrForbidden("akun sedang tidak aktif").WithDetail("status", user.Status)
	}
	return s.issue(ctx, *user)
}

// Refresh menukar refresh token dengan sesi baru, sekaligus memutar token lama.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (Session, error) {
	tokenID, userID, err := s.tokens.ParseRefresh(refreshToken)
	if err != nil {
		return Session{}, err
	}
	owner, found, err := s.refresh.UserID(ctx, tokenID)
	if err != nil {
		return Session{}, err
	}
	if !found || owner != userID {
		return Session{}, domain.ErrUnauthorized("refresh token sudah tidak berlaku")
	}

	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return Session{}, err
	}
	if !user.IsActive() {
		return Session{}, domain.ErrForbidden("akun sedang tidak aktif").WithDetail("status", user.Status)
	}
	if err := s.refresh.Revoke(ctx, tokenID); err != nil {
		return Session{}, err
	}
	return s.issue(ctx, *user)
}

// SwitchRole mengubah peran aktif akun setelah memverifikasi haknya.
func (s *Service) SwitchRole(ctx context.Context, userID string, role domain.Role) (Session, error) {
	if !role.Valid() {
		return Session{}, domain.ErrValidation("peran tidak dikenal")
	}
	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return Session{}, err
	}
	if !user.HasRole(role) {
		return Session{}, domain.ErrRoleNotAvailable(string(role))
	}
	if role == domain.RoleDriver {
		if err := s.ensureDriverApproved(ctx, userID); err != nil {
			return Session{}, err
		}
	}
	if user.ActiveRole != role {
		if err := s.users.UpdateActiveRole(ctx, userID, role); err != nil {
			return Session{}, err
		}
		user.ActiveRole = role
	}
	return s.issue(ctx, *user)
}

// Logout mencabut refresh token bila disertakan.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return nil
	}
	tokenID, _, err := s.tokens.ParseRefresh(refreshToken)
	if err != nil {
		// Token yang sudah tidak valid dianggap sudah tercabut.
		return nil
	}
	return s.refresh.Revoke(ctx, tokenID)
}

// Me mengambil profil lengkap akun yang sedang login.
func (s *Service) Me(ctx context.Context, userID string) (Me, error) {
	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return Me{}, err
	}
	result := Me{
		User:   user.Auth(),
		Email:  user.Email,
		Phone:  user.Phone,
		Status: user.Status,
	}
	if user.HasRole(domain.RoleDriver) {
		driver, err := s.drivers.ByID(ctx, userID)
		if err == nil {
			result.Driver = driver
		} else if domain.AsAPIError(err).Code != domain.CodeNotFound {
			return Me{}, err
		}
	}
	return result, nil
}

// chooseRole menentukan peran aktif saat login.
func (s *Service) chooseRole(ctx context.Context, user *domain.User, requested *domain.Role) (domain.Role, error) {
	if requested != nil {
		if !user.HasRole(*requested) {
			return "", domain.ErrRoleNotAvailable(string(*requested))
		}
		if *requested == domain.RoleDriver {
			if err := s.ensureDriverApproved(ctx, user.ID); err != nil {
				return "", err
			}
		}
		return *requested, nil
	}
	if user.ActiveRole.Valid() && user.HasRole(user.ActiveRole) {
		return user.ActiveRole, nil
	}
	if len(user.Roles) > 0 {
		return user.Roles[0], nil
	}
	return domain.RolePassenger, nil
}

// ensureDriverApproved memastikan profil driver sudah disetujui admin.
func (s *Service) ensureDriverApproved(ctx context.Context, userID string) error {
	driver, err := s.drivers.ByID(ctx, userID)
	if err != nil {
		if domain.AsAPIError(err).Code == domain.CodeNotFound {
			return domain.ErrDriverNotApproved("PENDING")
		}
		return err
	}
	if !driver.Status.CanGoOnline() {
		return domain.ErrDriverNotApproved(string(driver.Status))
	}
	return nil
}

// registerByPhone membuat akun penumpang baru untuk nomor telepon yang belum terdaftar.
func (s *Service) registerByPhone(ctx context.Context, phone string) (*domain.User, error) {
	user := &domain.User{
		ID:         uuid.NewString(),
		Phone:      phone,
		FullName:   phone,
		Roles:      []domain.Role{domain.RolePassenger},
		ActiveRole: domain.RolePassenger,
		Status:     domain.UserStatusActive,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// issue menerbitkan pasangan token dan menyimpan refresh token.
func (s *Service) issue(ctx context.Context, user domain.User) (Session, error) {
	authUser := user.Auth()
	pair, err := s.tokens.Issue(authUser)
	if err != nil {
		return Session{}, err
	}
	if err := s.refresh.Save(ctx, pair.RefreshTokenID, user.ID, s.tokens.RefreshTTL()); err != nil {
		return Session{}, err
	}

	session := Session{User: authUser, Tokens: pair}
	if user.HasRole(domain.RoleDriver) {
		driver, err := s.drivers.ByID(ctx, user.ID)
		if err == nil {
			status := driver.Status
			session.DriverStatus = &status
		} else if domain.AsAPIError(err).Code != domain.CodeNotFound {
			return Session{}, err
		}
	}
	return session, nil
}

// randomCode menghasilkan kode numerik sepanjang digits.
func randomCode(digits int) (string, error) {
	limit := big.NewInt(1)
	for i := 0; i < digits; i++ {
		limit.Mul(limit, big.NewInt(10))
	}
	value, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", fmt.Errorf("buat kode otp: %w", err)
	}
	return fmt.Sprintf("%0*d", digits, value.Int64()), nil
}
