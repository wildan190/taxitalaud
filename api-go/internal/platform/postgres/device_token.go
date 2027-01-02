package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// DeviceTokenStore menyimpan token perangkat (FCM) pada PostgreSQL.
type DeviceTokenStore struct {
	db *sql.DB
}

// NewDeviceTokenStore membuat penyimpanan token perangkat baru.
func NewDeviceTokenStore(db *sql.DB) *DeviceTokenStore {
	return &DeviceTokenStore{db: db}
}

var _ domain.DeviceTokenRepository = (*DeviceTokenStore)(nil)

// Upsert menyimpan token perangkat baru atau memperbarui pemiliknya.
// Platform kosong diperlakukan sebagai "android".
func (r *DeviceTokenStore) Upsert(ctx context.Context, t *domain.DeviceToken) error {
	const query = `
		INSERT INTO device_tokens (token, user_id, platform, updated_at)
		VALUES ($1, $2::uuid, COALESCE(NULLIF($3, ''), 'android'), now())
		ON CONFLICT (token) DO UPDATE SET
		    user_id = EXCLUDED.user_id,
		    platform = EXCLUDED.platform,
		    updated_at = now()`
	if _, err := r.db.ExecContext(ctx, query, t.Token, t.UserID, t.Platform); err != nil {
		return fmt.Errorf("simpan token perangkat: %w", err)
	}
	return nil
}

// DeleteByToken menghapus satu token perangkat.
func (r *DeviceTokenStore) DeleteByToken(ctx context.Context, token string) error {
	const query = `DELETE FROM device_tokens WHERE token = $1`
	if _, err := r.db.ExecContext(ctx, query, token); err != nil {
		return fmt.Errorf("hapus token perangkat: %w", err)
	}
	return nil
}

// ListByUser mengambil seluruh token perangkat milik seorang pengguna.
func (r *DeviceTokenStore) ListByUser(ctx context.Context, userID string) ([]domain.DeviceToken, error) {
	const query = `
		SELECT token, user_id::text, platform, updated_at
		FROM device_tokens WHERE user_id = $1::uuid ORDER BY updated_at DESC`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("daftar token perangkat: %w", err)
	}
	defer func() { _ = rows.Close() }()

	tokens := make([]domain.DeviceToken, 0)
	for rows.Next() {
		var t domain.DeviceToken
		if err := rows.Scan(&t.Token, &t.UserID, &t.Platform, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("baca token perangkat: %w", err)
		}
		tokens = append(tokens, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi token perangkat: %w", err)
	}
	return tokens, nil
}

// DeleteByTokens menghapus beberapa token perangkat sekaligus. Dipakai untuk
// membersihkan token yang tidak lagi terdaftar di FCM (best-effort).
func (r *DeviceTokenStore) DeleteByTokens(ctx context.Context, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}
	placeholders := make([]string, len(tokens))
	args := make([]any, len(tokens))
	for i, token := range tokens {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = token
	}
	query := `DELETE FROM device_tokens WHERE token IN (` + strings.Join(placeholders, ", ") + `)`
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("hapus token perangkat: %w", err)
	}
	return nil
}
