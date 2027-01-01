package admin

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// CreateUser membuat akun baru, sekaligus profil driver bila peran DRIVER diminta.
func (s *Service) CreateUser(ctx context.Context, actor Actor, in CreateUserInput) (*domain.User, *domain.Driver, error) {
	fullName := strings.TrimSpace(in.FullName)
	email := strings.TrimSpace(in.Email)
	phone := strings.TrimSpace(in.Phone)

	if fullName == "" {
		return nil, nil, domain.ErrValidation("nama lengkap wajib diisi")
	}
	if len(in.Password) < 8 {
		return nil, nil, domain.ErrValidation("kata sandi minimal 8 karakter")
	}
	if email == "" && phone == "" {
		return nil, nil, domain.ErrValidation("email atau nomor telepon wajib diisi")
	}
	if len(in.Roles) == 0 {
		return nil, nil, domain.ErrValidation("minimal satu peran wajib dipilih")
	}

	roles := make([]domain.Role, 0, len(in.Roles))
	for _, role := range in.Roles {
		if !role.Valid() {
			return nil, nil, domain.ErrValidation("peran tidak dikenal")
		}
		roles = append(roles, role)
	}
	hasDriver := containsRole(roles, domain.RoleDriver)
	if hasDriver {
		if in.Driver == nil {
			return nil, nil, domain.ErrValidation("profil kendaraan wajib diisi untuk peran DRIVER")
		}
		if !in.Driver.VehicleType.Valid() {
			return nil, nil, domain.ErrValidation("jenis kendaraan harus TAXI atau OJEK")
		}
		if strings.TrimSpace(in.Driver.LicenseNumber) == "" || strings.TrimSpace(in.Driver.VehiclePlate) == "" {
			return nil, nil, domain.ErrValidation("nomor SIM dan plat kendaraan wajib diisi")
		}
	}

	for _, identity := range []string{email, phone} {
		if identity == "" {
			continue
		}
		if _, err := s.users.ByLogin(ctx, identity); err == nil {
			return nil, nil, domain.ErrConflict(domain.CodeConflict, "email atau nomor telepon sudah terdaftar")
		} else if domain.AsAPIError(err).Code != domain.CodeNotFound {
			return nil, nil, err
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.opts.BcryptCost)
	if err != nil {
		return nil, nil, domain.ErrInternal("gagal mengenkripsi kata sandi")
	}

	user := &domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
		FullName:     fullName,
		Roles:        roles,
		ActiveRole:   roles[0],
		Status:       domain.UserStatusActive,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, nil, err
	}

	var driver *domain.Driver
	if hasDriver {
		driver = &domain.Driver{
			UserID:        user.ID,
			FullName:      user.FullName,
			Phone:         user.Phone,
			LicenseNumber: strings.TrimSpace(in.Driver.LicenseNumber),
			VehicleType:   in.Driver.VehicleType,
			VehiclePlate:  strings.TrimSpace(in.Driver.VehiclePlate),
			VehicleBrand:  strings.TrimSpace(in.Driver.VehicleBrand),
			VehicleColor:  strings.TrimSpace(in.Driver.VehicleColor),
			Status:        domain.DriverStatusPending,
		}
		if err := s.drivers.Upsert(ctx, driver); err != nil {
			return nil, nil, err
		}
	}

	s.record(ctx, actor, "user.create", "user", user.ID, nil, map[string]any{
		"email": user.Email, "phone": user.Phone, "roles": domain.RolesToStrings(roles),
	})
	return user, driver, nil
}
