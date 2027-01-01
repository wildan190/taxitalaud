package auth

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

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
