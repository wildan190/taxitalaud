package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// TopUpRepository menyimpan transaksi top-up saldo dompet pada PostgreSQL.
type TopUpRepository struct {
	db *sql.DB
}

// NewTopUpRepository membuat penyimpanan top-up baru.
func NewTopUpRepository(db *sql.DB) *TopUpRepository {
	return &TopUpRepository{db: db}
}

var _ domain.TopUpRepository = (*TopUpRepository)(nil)

const topUpColumns = `t.id::text, t.user_id::text, COALESCE(u.full_name, ''),
	t.order_id, t.gross_amount_idr, t.status, t.payment_token, t.payment_type,
	t.payment_channel, t.payment_number, t.payment_biller_code, t.payment_qr_url, t.payment_expires_at,
	t.paid_at, t.created_at, t.updated_at`

// scanTopUp memetakan satu baris (dengan join users) menjadi entitas domain.
func scanTopUp(row interface{ Scan(dest ...any) error }) (*domain.TopUp, error) {
	var (
		topup          domain.TopUp
		paymentExpires sql.NullTime
		paidAt         sql.NullTime
	)
	if err := row.Scan(
		&topup.ID, &topup.UserID, &topup.UserName,
		&topup.OrderID, &topup.GrossAmountIDR, &topup.Status,
		&topup.PaymentToken, &topup.PaymentType,
		&topup.PaymentChannel, &topup.PaymentNumber, &topup.PaymentBillerCode, &topup.PaymentQRURL, &paymentExpires,
		&paidAt, &topup.CreatedAt, &topup.UpdatedAt,
	); err != nil {
		return nil, err
	}
	topup.PaymentExpiresAt = nullTimePtr(paymentExpires)
	topup.PaidAt = nullTimePtr(paidAt)
	return &topup, nil
}

// Create menyimpan transaksi top-up baru (berstatus PENDING).
func (r *TopUpRepository) Create(ctx context.Context, t *domain.TopUp) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.Status == "" {
		t.Status = domain.TopUpStatusPending
	}
	const query = `
		INSERT INTO topups (id, user_id, order_id, gross_amount_idr, status, payment_token, payment_type,
			payment_channel, payment_number, payment_biller_code, payment_qr_url, payment_expires_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING created_at, updated_at`
	if err := r.db.QueryRowContext(ctx, query,
		t.ID, t.UserID, t.OrderID, t.GrossAmountIDR, string(t.Status), t.PaymentToken, t.PaymentType,
		t.PaymentChannel, t.PaymentNumber, t.PaymentBillerCode, t.PaymentQRURL, t.PaymentExpiresAt,
	).Scan(&t.CreatedAt, &t.UpdatedAt); err != nil {
		if isUniqueViolation(err, "topups_order_uniq") {
			return domain.ErrConflict(domain.CodeConflict, "order top-up sudah dipakai")
		}
		return fmt.Errorf("simpan top-up: %w", err)
	}
	return nil
}

// ByID mengambil transaksi top-up berdasarkan id.
func (r *TopUpRepository) ByID(ctx context.Context, id string) (*domain.TopUp, error) {
	query := `SELECT ` + topUpColumns + ` FROM topups t
		LEFT JOIN users u ON u.id = t.user_id WHERE t.id = $1::uuid`
	topup, err := scanTopUp(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("top-up")
	}
	if err != nil {
		return nil, fmt.Errorf("baca top-up: %w", err)
	}
	return topup, nil
}

// ByOrderID mengambil transaksi top-up berdasarkan order_id Midtrans.
func (r *TopUpRepository) ByOrderID(ctx context.Context, orderID string) (*domain.TopUp, error) {
	query := `SELECT ` + topUpColumns + ` FROM topups t
		LEFT JOIN users u ON u.id = t.user_id WHERE t.order_id = $1`
	topup, err := scanTopUp(r.db.QueryRowContext(ctx, query, strings.TrimSpace(orderID)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("top-up")
	}
	if err != nil {
		return nil, fmt.Errorf("baca top-up: %w", err)
	}
	return topup, nil
}

// Settle menerapkan status akhir top-up secara idempoten. Bila status baru
// PAID dan top-up masih PENDING, saldo dompet pengguna ditambah tepat sekali
// di dalam transaksi yang sama, sehingga notifikasi webhook berulang tidak
// menambah saldo berkali-kali.
func (r *TopUpRepository) Settle(ctx context.Context, id string, status domain.TopUpStatus, paymentType string, at time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi top-up: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var (
		userID  string
		amount  int64
		current domain.TopUpStatus
	)
	const lockQuery = `SELECT user_id::text, gross_amount_idr, status FROM topups WHERE id = $1::uuid FOR UPDATE`
	if err := tx.QueryRowContext(ctx, lockQuery, id).Scan(&userID, &amount, &current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound("top-up")
		}
		return fmt.Errorf("kunci top-up: %w", err)
	}
	// Status akhir tidak boleh berubah lagi; status yang sama tidak diulang.
	if current.IsFinal() || current == status {
		return nil
	}

	var paidAt any
	if status == domain.TopUpStatusPaid {
		paidAt = at
		const creditQuery = `
			INSERT INTO wallets (user_id, balance_idr, updated_at)
			VALUES ($1::uuid, $2, now())
			ON CONFLICT (user_id) DO UPDATE SET
				balance_idr = wallets.balance_idr + EXCLUDED.balance_idr,
				updated_at  = now()`
		if _, err := tx.ExecContext(ctx, creditQuery, userID, amount); err != nil {
			return fmt.Errorf("kredit saldo dompet: %w", err)
		}
	}

	const updateQuery = `
		UPDATE topups
		SET status = $2, payment_type = CASE WHEN $3 <> '' THEN $3 ELSE payment_type END,
		    paid_at = $4, updated_at = now()
		WHERE id = $1::uuid`
	if _, err := tx.ExecContext(ctx, updateQuery, id, string(status), paymentType, paidAt); err != nil {
		return fmt.Errorf("perbarui top-up: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("simpan top-up: %w", err)
	}
	return nil
}

// List mengambil riwayat top-up dengan paginasi beserta total keseluruhan.
func (r *TopUpRepository) List(ctx context.Context, f domain.TopUpFilter) ([]domain.TopUp, int, error) {
	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	conditions := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if strings.TrimSpace(f.UserID) != "" {
		args = append(args, f.UserID)
		conditions = append(conditions, fmt.Sprintf("t.user_id = $%d::uuid", len(args)))
	}
	if f.Status != "" {
		args = append(args, string(f.Status))
		conditions = append(conditions, fmt.Sprintf("t.status = $%d", len(args)))
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	countQuery := `SELECT COUNT(*) FROM topups t` + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung top-up: %w", err)
	}

	args = append(args, limit, offset)
	query := `SELECT ` + topUpColumns + ` FROM topups t
		LEFT JOIN users u ON u.id = t.user_id` + where +
		fmt.Sprintf(" ORDER BY t.created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar top-up: %w", err)
	}
	defer func() { _ = rows.Close() }()

	topups := make([]domain.TopUp, 0)
	for rows.Next() {
		topup, err := scanTopUp(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("baca top-up: %w", err)
		}
		topups = append(topups, *topup)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi top-up: %w", err)
	}
	return topups, total, nil
}
