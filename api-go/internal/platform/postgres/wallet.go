package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// WalletRepository menyimpan saldo dompet penumpang pada PostgreSQL.
type WalletRepository struct {
	db *sql.DB
}

// NewWalletRepository membuat penyimpanan dompet baru.
func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

var _ domain.WalletRepository = (*WalletRepository)(nil)

// Get mengambil dompet pengguna. Dompet dibuat lebih dulu bila belum ada agar
// penumpang baru selalu memiliki saldo nol tanpa galat.
func (r *WalletRepository) Get(ctx context.Context, userID string) (*domain.Wallet, error) {
	const query = `
		INSERT INTO wallets (user_id, balance_idr) VALUES ($1::uuid, 0)
		ON CONFLICT (user_id) DO NOTHING`
	if _, err := r.db.ExecContext(ctx, query, userID); err != nil {
		return nil, fmt.Errorf("siapkan dompet: %w", err)
	}
	const selectQuery = `SELECT user_id::text, balance_idr, updated_at FROM wallets WHERE user_id = $1::uuid`
	var wallet domain.Wallet
	if err := r.db.QueryRowContext(ctx, selectQuery, userID).Scan(
		&wallet.UserID, &wallet.BalanceIDR, &wallet.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("baca dompet: %w", err)
	}
	return &wallet, nil
}

// Credit menambah saldo dompet dan mengembalikan saldo terbaru.
func (r *WalletRepository) Credit(ctx context.Context, userID string, amountIDR int64) (*domain.Wallet, error) {
	const query = `
		INSERT INTO wallets (user_id, balance_idr, updated_at)
		VALUES ($1::uuid, $2, now())
		ON CONFLICT (user_id) DO UPDATE SET
			balance_idr = wallets.balance_idr + EXCLUDED.balance_idr,
			updated_at  = now()
		RETURNING user_id::text, balance_idr, updated_at`
	var wallet domain.Wallet
	if err := r.db.QueryRowContext(ctx, query, userID, amountIDR).Scan(
		&wallet.UserID, &wallet.BalanceIDR, &wallet.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("tambah saldo dompet: %w", err)
	}
	return &wallet, nil
}

// Debit mengurangi saldo dompet. Update bersyarat (balance_idr >= jumlah)
// menjamin saldo tidak pernah negatif meski dua permintaan datang bersamaan.
func (r *WalletRepository) Debit(ctx context.Context, userID string, amountIDR int64) (*domain.Wallet, error) {
	const query = `
		UPDATE wallets
		SET balance_idr = balance_idr - $2, updated_at = now()
		WHERE user_id = $1::uuid AND balance_idr >= $2
		RETURNING user_id::text, balance_idr, updated_at`
	var wallet domain.Wallet
	err := r.db.QueryRowContext(ctx, query, userID, amountIDR).Scan(
		&wallet.UserID, &wallet.BalanceIDR, &wallet.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrValidation("saldo dompet tidak mencukupi")
	}
	if err != nil {
		return nil, fmt.Errorf("kurangi saldo dompet: %w", err)
	}
	return &wallet, nil
}
