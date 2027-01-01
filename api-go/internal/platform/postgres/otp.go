package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// OTPRepository menyimpan kode OTP pada PostgreSQL.
type OTPRepository struct {
	db *sql.DB
}

// NewOTPRepository membuat penyimpanan kode OTP baru.
func NewOTPRepository(db *sql.DB) *OTPRepository {
	return &OTPRepository{db: db}
}

var _ domain.OTPRepository = (*OTPRepository)(nil)

const otpColumns = `id::text, phone, code_hash, attempts, expires_at, consumed_at, created_at`

// scanOTP memetakan satu baris tabel otp_codes menjadi entitas domain.
func scanOTP(row interface{ Scan(dest ...any) error }) (*domain.OTPCode, error) {
	var (
		code       domain.OTPCode
		consumedAt sql.NullTime
	)
	if err := row.Scan(
		&code.ID, &code.Phone, &code.CodeHash, &code.Attempts,
		&code.ExpiresAt, &consumedAt, &code.CreatedAt,
	); err != nil {
		return nil, err
	}
	code.ConsumedAt = nullTimePtr(consumedAt)
	return &code, nil
}

// Create menyimpan kode OTP baru memakai UUID yang dibuat di sisi Go.
func (r *OTPRepository) Create(ctx context.Context, code *domain.OTPCode) error {
	if code.ID == "" {
		code.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO otp_codes (id, phone, code_hash, attempts, expires_at, consumed_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6)
		RETURNING created_at`
	if err := r.db.QueryRowContext(ctx, query,
		code.ID, code.Phone, code.CodeHash, code.Attempts, code.ExpiresAt, code.ConsumedAt,
	).Scan(&code.CreatedAt); err != nil {
		return fmt.Errorf("simpan otp: %w", err)
	}
	return nil
}

// LatestActive mengambil kode OTP terbaru yang belum terpakai dan belum kedaluwarsa.
func (r *OTPRepository) LatestActive(ctx context.Context, phone string) (*domain.OTPCode, error) {
	query := `SELECT ` + otpColumns + ` FROM otp_codes
		WHERE phone = $1 AND consumed_at IS NULL AND expires_at > now()
		ORDER BY created_at DESC LIMIT 1`
	code, err := scanOTP(r.db.QueryRowContext(ctx, query, phone))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("baca otp: %w", err)
	}
	return code, nil
}

// IncrementAttempts menambah penghitung percobaan verifikasi kode OTP.
func (r *OTPRepository) IncrementAttempts(ctx context.Context, id string) error {
	const query = `UPDATE otp_codes SET attempts = attempts + 1 WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("tambah percobaan otp: %w", err)
	}
	return nil
}

// Consume menandai kode OTP sudah terpakai.
func (r *OTPRepository) Consume(ctx context.Context, id string, at time.Time) error {
	const query = `UPDATE otp_codes SET consumed_at = $2 WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, id, at); err != nil {
		return fmt.Errorf("tandai otp terpakai: %w", err)
	}
	return nil
}
