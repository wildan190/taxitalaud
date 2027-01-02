package auth

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// GoogleIdentity adalah data akun Google terverifikasi yang diteruskan lapisan
// HTTP (hasil verifikasi ID token) ke layanan autentikasi.
type GoogleIdentity struct {
	Subject       string
	Email         string
	Name          string
	EmailVerified bool
}

// LoginWithGoogle memakai akun yang sudah ada (dicocokkan lewat email) atau
// membuat akun penumpang baru, lalu menerbitkan sesi. Email wajib sudah
// terverifikasi Google agar tidak dapat dipalsukan.
func (s *Service) LoginWithGoogle(ctx context.Context, ident GoogleIdentity) (Session, error) {
	email := strings.ToLower(strings.TrimSpace(ident.Email))
	if email == "" {
		return Session{}, domain.ErrValidation("akun Google tidak menyertakan email")
	}
	if !ident.EmailVerified {
		return Session{}, domain.ErrValidation("email akun Google belum terverifikasi")
	}

	user, err := s.users.ByLogin(ctx, email)
	if err == nil {
		if !user.IsActive() {
			return Session{}, domain.ErrForbidden("akun sedang tidak aktif").WithDetail("status", user.Status)
		}
		activeRole, err := s.chooseRole(ctx, user, nil)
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
	if !domain.IsAPIError(err) || domain.AsAPIError(err).Code != domain.CodeNotFound {
		return Session{}, err
	}

	// Akun belum ada: buat penumpang baru. Kata sandi diisi acak (tidak
	// terbaca) sehingga akun hanya dapat diakses lewat Google.
	fullName := strings.TrimSpace(ident.Name)
	if fullName == "" {
		fullName = email
	}
	hash, err := s.HashPassword(uuid.NewString() + uuid.NewString())
	if err != nil {
		return Session{}, err
	}
	created := &domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
		Roles:        []domain.Role{domain.RolePassenger},
		ActiveRole:   domain.RolePassenger,
		Status:       domain.UserStatusActive,
	}
	if err := s.users.Create(ctx, created); err != nil {
		return Session{}, err
	}
	return s.issue(ctx, *created)
}
