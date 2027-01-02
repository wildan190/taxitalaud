package auth

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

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

// Register membuat akun penumpang baru berbasis email/telepon + kata sandi,
// lalu langsung menerbitkan sesi agar pengguna tidak perlu login ulang.
func (s *Service) Register(ctx context.Context, fullName, email, phone, password string) (Session, error) {
	fullName = strings.TrimSpace(fullName)
	email = strings.TrimSpace(email)
	phone = strings.TrimSpace(phone)

	if fullName == "" {
		return Session{}, domain.ErrValidation("nama lengkap wajib diisi")
	}
	if email == "" && phone == "" {
		return Session{}, domain.ErrValidation("email atau nomor telepon wajib diisi")
	}
	if len(password) < 8 {
		return Session{}, domain.ErrValidation("kata sandi minimal 8 karakter")
	}

	// Tolak bila email/telepon sudah dipakai akun lain.
	for _, identity := range []string{email, phone} {
		if identity == "" {
			continue
		}
		if _, err := s.users.ByLogin(ctx, identity); err == nil {
			return Session{}, domain.ErrConflict(domain.CodeConflict, "email atau nomor telepon sudah terdaftar")
		} else if domain.AsAPIError(err).Code != domain.CodeNotFound {
			return Session{}, err
		}
	}

	hash, err := s.HashPassword(password)
	if err != nil {
		return Session{}, err
	}

	user := &domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		Phone:        phone,
		PasswordHash: hash,
		FullName:     fullName,
		Roles:        []domain.Role{domain.RolePassenger},
		ActiveRole:   domain.RolePassenger,
		Status:       domain.UserStatusActive,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return Session{}, err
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
