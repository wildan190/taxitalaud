package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// PointRepository menyimpan saldo poin bonus pengguna pada PostgreSQL.
type PointRepository struct {
	db *sql.DB
}

// NewPointRepository membuat penyimpanan poin baru.
func NewPointRepository(db *sql.DB) *PointRepository {
	return &PointRepository{db: db}
}

var _ domain.PointRepository = (*PointRepository)(nil)

// Get mengambil saldo poin pengguna; akun dibuat lebih dulu bila belum ada.
func (r *PointRepository) Get(ctx context.Context, userID string) (*domain.PointAccount, error) {
	const ensure = `INSERT INTO point_accounts (user_id, balance) VALUES ($1::uuid, 0)
		ON CONFLICT (user_id) DO NOTHING`
	if _, err := r.db.ExecContext(ctx, ensure, userID); err != nil {
		return nil, fmt.Errorf("siapkan akun poin: %w", err)
	}
	const query = `SELECT user_id::text, balance, updated_at FROM point_accounts WHERE user_id = $1::uuid`
	var account domain.PointAccount
	if err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&account.UserID, &account.Balance, &account.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("baca akun poin: %w", err)
	}
	return &account, nil
}

// Credit menambah poin dan mencatat mutasi dalam satu transaksi.
func (r *PointRepository) Credit(ctx context.Context, userID string, amount int64, tripID, reason string) (*domain.PointAccount, error) {
	if amount <= 0 {
		return r.Get(ctx, userID)
	}
	return r.apply(ctx, userID, amount, tripID, reason)
}

// Debit mengurangi poin (gagal bila tidak mencukupi) dan mencatat mutasi.
func (r *PointRepository) Debit(ctx context.Context, userID string, amount int64, tripID, reason string) (*domain.PointAccount, error) {
	if amount <= 0 {
		return r.Get(ctx, userID)
	}
	return r.apply(ctx, userID, -amount, tripID, reason)
}

// apply menerapkan mutasi poin (positif menambah, negatif mengurangi) secara
// atomik: update saldo bersyarat + catat riwayat.
func (r *PointRepository) apply(ctx context.Context, userID string, delta int64, tripID, reason string) (*domain.PointAccount, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi poin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	const ensure = `INSERT INTO point_accounts (user_id, balance) VALUES ($1::uuid, 0)
		ON CONFLICT (user_id) DO NOTHING`
	if _, err := tx.ExecContext(ctx, ensure, userID); err != nil {
		return nil, fmt.Errorf("siapkan akun poin: %w", err)
	}

	const update = `
		UPDATE point_accounts
		SET balance = balance + $2, updated_at = now()
		WHERE user_id = $1::uuid AND balance + $2 >= 0
		RETURNING user_id::text, balance, updated_at`
	var account domain.PointAccount
	if err := tx.QueryRowContext(ctx, update, userID, delta).Scan(
		&account.UserID, &account.Balance, &account.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrValidation("poin tidak mencukupi")
		}
		return nil, fmt.Errorf("ubah saldo poin: %w", err)
	}

	const insert = `
		INSERT INTO point_entries (user_id, trip_id, delta, reason)
		VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4)`
	if _, err := tx.ExecContext(ctx, insert, userID, tripID, delta, reason); err != nil {
		return nil, fmt.Errorf("catat mutasi poin: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("simpan mutasi poin: %w", err)
	}
	return &account, nil
}

// History mengambil riwayat mutasi poin beserta saldo berjalan.
func (r *PointRepository) History(ctx context.Context, userID string, limit, offset int) ([]domain.PointEntry, int, error) {
	var total int
	const countQuery = `SELECT COUNT(*) FROM point_entries WHERE user_id = $1::uuid`
	if err := r.db.QueryRowContext(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung riwayat poin: %w", err)
	}

	const query = `
		SELECT id, COALESCE(trip_id::text, ''), delta, reason, created_at, running
		FROM (
			SELECT id, trip_id, delta, reason, created_at,
			       SUM(delta) OVER (ORDER BY id) AS running
			FROM point_entries
			WHERE user_id = $1::uuid
		) t
		ORDER BY id DESC
		LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar riwayat poin: %w", err)
	}
	defer func() { _ = rows.Close() }()

	entries := make([]domain.PointEntry, 0)
	for rows.Next() {
		var entry domain.PointEntry
		if err := rows.Scan(&entry.ID, &entry.TripID, &entry.Delta, &entry.Reason, &entry.CreatedAt, &entry.Balance); err != nil {
			return nil, 0, fmt.Errorf("baca riwayat poin: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi riwayat poin: %w", err)
	}
	return entries, total, nil
}
