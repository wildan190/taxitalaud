package domain

import (
	"fmt"
	"strings"
	"time"
)

// Role adalah peran akun pada sistem multi-role satu aplikasi.
type Role string

const (
	RolePassenger Role = "PASSENGER"
	RoleDriver    Role = "DRIVER"
	RoleAdmin     Role = "ADMIN"
)

// AllRoles memuat seluruh peran yang dikenal sistem.
var AllRoles = []Role{RolePassenger, RoleDriver, RoleAdmin}

// Valid melaporkan apakah peran termasuk peran yang dikenal.
func (r Role) Valid() bool {
	for _, candidate := range AllRoles {
		if candidate == r {
			return true
		}
	}
	return false
}

// ParseRole mengubah string menjadi Role dan menolak nilai tak dikenal.
func ParseRole(raw string) (Role, error) {
	role := Role(strings.ToUpper(strings.TrimSpace(raw)))
	if !role.Valid() {
		return "", ErrValidation(fmt.Sprintf("peran %q tidak dikenal", raw))
	}
	return role, nil
}

// UserStatus adalah status keaktifan akun.
type UserStatus string

const (
	UserStatusActive    UserStatus = "ACTIVE"
	UserStatusSuspended UserStatus = "SUSPENDED"
	UserStatusBlocked   UserStatus = "BLOCKED"
)

// User adalah akun tunggal yang dapat memiliki beberapa peran.
type User struct {
	ID           string
	Email        string
	Phone        string
	PasswordHash string
	FullName     string
	Roles        []Role
	ActiveRole   Role
	Status       UserStatus
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// HasRole melaporkan apakah akun memiliki peran tertentu.
func (u User) HasRole(role Role) bool {
	for _, owned := range u.Roles {
		if owned == role {
			return true
		}
	}
	return false
}

// IsActive melaporkan apakah akun boleh dipakai untuk login.
func (u User) IsActive() bool {
	return u.Status == UserStatusActive
}

// AuthUser adalah potret akun yang disimpan pada klaim token dan konteks request.
type AuthUser struct {
	ID         string `json:"id"`
	FullName   string `json:"full_name"`
	Roles      []Role `json:"roles"`
	ActiveRole Role   `json:"active_role"`
}

// Auth memotong data akun menjadi potret ringan untuk token.
func (u User) Auth() AuthUser {
	return AuthUser{ID: u.ID, FullName: u.FullName, Roles: u.Roles, ActiveRole: u.ActiveRole}
}

// HasRole melaporkan apakah pemilik klaim memiliki peran tertentu.
func (a AuthUser) HasRole(role Role) bool {
	for _, owned := range a.Roles {
		if owned == role {
			return true
		}
	}
	return false
}

// RolesToStrings mengubah daftar peran menjadi string untuk serialisasi.
func RolesToStrings(roles []Role) []string {
	out := make([]string, 0, len(roles))
	for _, role := range roles {
		out = append(out, string(role))
	}
	return out
}

// RolesFromStrings mengubah daftar string menjadi peran valid, mengabaikan yang tak dikenal.
func RolesFromStrings(raw []string) []Role {
	out := make([]Role, 0, len(raw))
	for _, item := range raw {
		role := Role(strings.ToUpper(strings.TrimSpace(item)))
		if role.Valid() {
			out = append(out, role)
		}
	}
	return out
}
