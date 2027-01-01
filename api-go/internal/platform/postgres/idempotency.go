package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// IdempotencyStore menyimpan kunci idempotensi pada PostgreSQL sehingga
// jaminan "sekali eksekusi" tetap berlaku meski API di-restart.
type IdempotencyStore struct {
	db *sql.DB
}

// NewIdempotencyStore membuat penyimpanan kunci idempotensi baru.
func NewIdempotencyStore(db *sql.DB) *IdempotencyStore {
	return &IdempotencyStore{db: db}
}

var _ domain.IdempotencyStore = (*IdempotencyStore)(nil)

// Claim mengambil hak memproses sebuah kunci. False berarti kunci sudah ada.
func (s *IdempotencyStore) Claim(ctx context.Context, record *domain.IdempotencyRecord) (bool, error) {
	const query = `
		INSERT INTO idempotency_keys (key, endpoint, user_id, request_hash, status_code)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, 0)
		ON CONFLICT (key) DO NOTHING`

	result, err := s.db.ExecContext(ctx, query, record.Key, record.Endpoint, record.UserID, record.RequestHash)
	if err != nil {
		return false, fmt.Errorf("klaim idempotency key: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected == 1, nil
}

// Get mengambil catatan idempotensi berdasarkan kunci.
func (s *IdempotencyStore) Get(ctx context.Context, key string) (*domain.IdempotencyRecord, error) {
	const query = `
		SELECT key, endpoint, COALESCE(user_id::text, ''), request_hash,
		       status_code, response_body, created_at
		FROM idempotency_keys WHERE key = $1`

	var (
		record       domain.IdempotencyRecord
		responseBody sql.NullString
	)
	err := s.db.QueryRowContext(ctx, query, key).Scan(
		&record.Key, &record.Endpoint, &record.UserID, &record.RequestHash,
		&record.StatusCode, &responseBody, &record.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("baca idempotency key: %w", err)
	}
	if responseBody.Valid {
		record.ResponseBody = []byte(responseBody.String)
	}
	return &record, nil
}

// Save menyimpan hasil pemrosesan agar dapat diputar ulang.
func (s *IdempotencyStore) Save(ctx context.Context, record *domain.IdempotencyRecord) error {
	const query = `
		UPDATE idempotency_keys
		SET status_code = $2, response_body = NULLIF($3, '')::jsonb
		WHERE key = $1`

	if _, err := s.db.ExecContext(ctx, query, record.Key, record.StatusCode, string(record.ResponseBody)); err != nil {
		return fmt.Errorf("simpan hasil idempotent: %w", err)
	}
	return nil
}
