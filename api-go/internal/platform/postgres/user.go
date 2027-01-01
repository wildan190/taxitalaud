package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// UserRepository menyimpan akun pengguna pada PostgreSQL.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository membuat penyimpanan akun baru.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

var _ domain.UserRepository = (*UserRepository)(nil)

const userColumns = `id::text, COALESCE(email, ''), COALESCE(phone, ''), password_hash, full_name,
	array_to_string(roles, ','), active_role, status, created_at, updated_at`

// scanUser memetakan satu baris tabel users menjadi entitas domain.
func scanUser(row interface{ Scan(dest ...any) error }) (*domain.User, error) {
	var (
		user  domain.User
		roles string
	)
	if err := row.Scan(
		&user.ID, &user.Email, &user.Phone, &user.PasswordHash, &user.FullName,
		&roles, &user.ActiveRole, &user.Status, &user.CreatedAt, &user.UpdatedAt,
	); err != nil {
		return nil, err
	}
	user.Roles = domain.RolesFromStrings(splitCSV(roles))
	return &user, nil
}

// Create menyimpan akun baru memakai UUID yang dibuat di sisi Go.
func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO users (id, email, phone, password_hash, full_name, roles, active_role, status)
		VALUES ($1::uuid, NULLIF($2, ''), NULLIF($3, ''), $4, $5, $6::text[],
		        COALESCE(NULLIF($7, ''), 'PASSENGER'), COALESCE(NULLIF($8, ''), 'ACTIVE'))
		RETURNING created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query,
		u.ID, u.Email, u.Phone, u.PasswordHash, u.FullName,
		pgArray(domain.RolesToStrings(u.Roles)), string(u.ActiveRole), string(u.Status),
	).Scan(&u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return fmt.Errorf("simpan user: %w", err)
	}
	return nil
}

// ByID mengambil akun berdasarkan id.
func (r *UserRepository) ByID(ctx context.Context, id string) (*domain.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE id = $1::uuid`
	user, err := scanUser(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("user")
	}
	if err != nil {
		return nil, fmt.Errorf("baca user: %w", err)
	}
	return user, nil
}

// ByLogin mengambil akun berdasarkan email atau nomor telepon.
func (r *UserRepository) ByLogin(ctx context.Context, login string) (*domain.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE email = $1 OR phone = $1 LIMIT 1`
	user, err := scanUser(r.db.QueryRowContext(ctx, query, login))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("user")
	}
	if err != nil {
		return nil, fmt.Errorf("baca user: %w", err)
	}
	return user, nil
}

// UpdateActiveRole mengubah peran aktif akun.
func (r *UserRepository) UpdateActiveRole(ctx context.Context, id string, role domain.Role) error {
	const query = `UPDATE users SET active_role = $2, updated_at = now() WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, id, string(role)); err != nil {
		return fmt.Errorf("ubah peran aktif user: %w", err)
	}
	return nil
}

// UpdateStatus mengubah status akun.
func (r *UserRepository) UpdateStatus(ctx context.Context, id string, status domain.UserStatus) error {
	const query = `UPDATE users SET status = $2, updated_at = now() WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, id, string(status)); err != nil {
		return fmt.Errorf("ubah status user: %w", err)
	}
	return nil
}

// List mengambil daftar akun, dapat disaring berdasarkan peran.
func (r *UserRepository) List(ctx context.Context, role domain.Role, limit, offset int) ([]domain.User, error) {
	query := `SELECT ` + userColumns + ` FROM users`
	args := make([]any, 0, 3)
	if role != "" {
		args = append(args, string(role))
		query += fmt.Sprintf(" WHERE $%d = ANY(roles)", len(args))
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("daftar user: %w", err)
	}
	defer func() { _ = rows.Close() }()

	users := make([]domain.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("baca user: %w", err)
		}
		users = append(users, *user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi user: %w", err)
	}
	return users, nil
}
