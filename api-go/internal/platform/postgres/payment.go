package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// PaymentSettingsRepository menyimpan konfigurasi pembayaran pada PostgreSQL.
type PaymentSettingsRepository struct {
	db *sql.DB
}

// NewPaymentSettingsRepository membuat penyimpanan konfigurasi pembayaran baru.
func NewPaymentSettingsRepository(db *sql.DB) *PaymentSettingsRepository {
	return &PaymentSettingsRepository{db: db}
}

var _ domain.PaymentSettingsRepository = (*PaymentSettingsRepository)(nil)

const paymentSettingsColumns = `cash_active, midtrans_active, wallet_active, midtrans_server_key,
	midtrans_client_key, midtrans_merchant_id, midtrans_mode,
	COALESCE(updated_by::text, ''), updated_at`

// Get mengambil konfigurasi pembayaran yang berlaku (selalu satu baris).
func (r *PaymentSettingsRepository) Get(ctx context.Context) (*domain.PaymentSettings, error) {
	query := `SELECT ` + paymentSettingsColumns + ` FROM payment_settings WHERE id`
	var settings domain.PaymentSettings
	if err := r.db.QueryRowContext(ctx, query).Scan(
		&settings.CashActive, &settings.MidtransActive, &settings.WalletActive, &settings.MidtransServerKey,
		&settings.MidtransClientKey, &settings.MidtransMerchantID, &settings.MidtransMode,
		&settings.UpdatedBy, &settings.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound("konfigurasi pembayaran")
		}
		return nil, fmt.Errorf("baca konfigurasi pembayaran: %w", err)
	}
	return &settings, nil
}

// Save menyimpan konfigurasi pembayaran tunggal.
func (r *PaymentSettingsRepository) Save(ctx context.Context, s *domain.PaymentSettings) error {
	const query = `
		INSERT INTO payment_settings (id, cash_active, midtrans_active, wallet_active, midtrans_server_key,
			midtrans_client_key, midtrans_merchant_id, midtrans_mode, updated_by, updated_at)
		VALUES (TRUE, $1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, now())
		ON CONFLICT (id) DO UPDATE SET
			cash_active          = EXCLUDED.cash_active,
			midtrans_active      = EXCLUDED.midtrans_active,
			wallet_active        = EXCLUDED.wallet_active,
			midtrans_server_key  = EXCLUDED.midtrans_server_key,
			midtrans_client_key  = EXCLUDED.midtrans_client_key,
			midtrans_merchant_id = EXCLUDED.midtrans_merchant_id,
			midtrans_mode        = EXCLUDED.midtrans_mode,
			updated_by           = EXCLUDED.updated_by,
			updated_at           = now()
		RETURNING updated_at`
	if err := r.db.QueryRowContext(ctx, query,
		s.CashActive, s.MidtransActive, s.WalletActive, s.MidtransServerKey, s.MidtransClientKey,
		s.MidtransMerchantID, string(s.MidtransMode), s.UpdatedBy,
	).Scan(&s.UpdatedAt); err != nil {
		return fmt.Errorf("simpan konfigurasi pembayaran: %w", err)
	}
	return nil
}
