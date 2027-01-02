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

// VoucherRepository menyimpan voucher diskon pada PostgreSQL.
type VoucherRepository struct {
	db *sql.DB
}

// NewVoucherRepository membuat penyimpanan voucher baru.
func NewVoucherRepository(db *sql.DB) *VoucherRepository {
	return &VoucherRepository{db: db}
}

var _ domain.VoucherRepository = (*VoucherRepository)(nil)

const voucherColumns = `id::text, code, description, discount_type, discount_value, max_discount,
	min_fare, quota, used_count, starts_at, ends_at, active,
	COALESCE(created_by::text, ''), created_at, updated_at`

// scanVoucher memetakan satu baris tabel vouchers menjadi entitas domain.
func scanVoucher(row interface{ Scan(dest ...any) error }) (*domain.Voucher, error) {
	var (
		voucher  domain.Voucher
		startsAt sql.NullTime
		endsAt   sql.NullTime
	)
	if err := row.Scan(
		&voucher.ID, &voucher.Code, &voucher.Description, &voucher.DiscountType,
		&voucher.DiscountValue, &voucher.MaxDiscount, &voucher.MinFare, &voucher.Quota,
		&voucher.UsedCount, &startsAt, &endsAt, &voucher.Active,
		&voucher.CreatedBy, &voucher.CreatedAt, &voucher.UpdatedAt,
	); err != nil {
		return nil, err
	}
	voucher.StartsAt = nullTimePtr(startsAt)
	voucher.EndsAt = nullTimePtr(endsAt)
	return &voucher, nil
}

// nullableTime mengubah pointer waktu menjadi nilai yang aman dikirim ke driver
// SQL: nil bila kosong, atau nilai waktunya bila terisi.
func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}

// List mengambil voucher dengan paginasi beserta total keseluruhan.
func (r *VoucherRepository) List(ctx context.Context, limit, offset int) ([]domain.Voucher, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vouchers`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung voucher: %w", err)
	}

	const query = `SELECT ` + voucherColumns + ` FROM vouchers ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar voucher: %w", err)
	}
	defer func() { _ = rows.Close() }()

	vouchers := make([]domain.Voucher, 0)
	for rows.Next() {
		voucher, err := scanVoucher(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("baca voucher: %w", err)
		}
		vouchers = append(vouchers, *voucher)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi voucher: %w", err)
	}
	return vouchers, total, nil
}

// ByID mengambil voucher berdasarkan id.
func (r *VoucherRepository) ByID(ctx context.Context, id string) (*domain.Voucher, error) {
	query := `SELECT ` + voucherColumns + ` FROM vouchers WHERE id = $1::uuid`
	voucher, err := scanVoucher(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("voucher")
	}
	if err != nil {
		return nil, fmt.Errorf("baca voucher: %w", err)
	}
	return voucher, nil
}

// ByCode mengambil voucher berdasarkan kode tanpa membedakan huruf besar/kecil.
func (r *VoucherRepository) ByCode(ctx context.Context, code string) (*domain.Voucher, error) {
	query := `SELECT ` + voucherColumns + ` FROM vouchers WHERE UPPER(code) = UPPER($1)`
	voucher, err := scanVoucher(r.db.QueryRowContext(ctx, query, strings.TrimSpace(code)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("voucher")
	}
	if err != nil {
		return nil, fmt.Errorf("baca voucher: %w", err)
	}
	return voucher, nil
}

// Create menyimpan voucher baru memakai UUID yang dibuat di sisi Go.
func (r *VoucherRepository) Create(ctx context.Context, v *domain.Voucher) error {
	if v.ID == "" {
		v.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO vouchers (
			id, code, description, discount_type, discount_value, max_discount,
			min_fare, quota, used_count, starts_at, ends_at, active, created_by
		) VALUES (
			$1::uuid, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12, NULLIF($13, '')::uuid
		)
		RETURNING created_at, updated_at`
	if err := r.db.QueryRowContext(ctx, query,
		v.ID, v.Code, v.Description, string(v.DiscountType), v.DiscountValue, v.MaxDiscount,
		v.MinFare, v.Quota, v.UsedCount, nullableTime(v.StartsAt), nullableTime(v.EndsAt), v.Active, v.CreatedBy,
	).Scan(&v.CreatedAt, &v.UpdatedAt); err != nil {
		if isUniqueViolation(err, "vouchers_code_uniq") {
			return domain.ErrConflict(domain.CodeConflict, "kode voucher sudah dipakai")
		}
		return fmt.Errorf("simpan voucher: %w", err)
	}
	return nil
}

// Update mengubah voucher yang sudah ada.
func (r *VoucherRepository) Update(ctx context.Context, v *domain.Voucher) error {
	const query = `
		UPDATE vouchers
		SET code = $2, description = $3, discount_type = $4, discount_value = $5,
		    max_discount = $6, min_fare = $7, quota = $8,
		    starts_at = $9, ends_at = $10, active = $11, updated_at = now()
		WHERE id = $1::uuid
		RETURNING updated_at`
	err := r.db.QueryRowContext(ctx, query,
		v.ID, v.Code, v.Description, string(v.DiscountType), v.DiscountValue,
		v.MaxDiscount, v.MinFare, v.Quota,
		nullableTime(v.StartsAt), nullableTime(v.EndsAt), v.Active,
	).Scan(&v.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound("voucher")
	}
	if err != nil {
		if isUniqueViolation(err, "vouchers_code_uniq") {
			return domain.ErrConflict(domain.CodeConflict, "kode voucher sudah dipakai")
		}
		return fmt.Errorf("ubah voucher: %w", err)
	}
	return nil
}

// Delete menghapus voucher berdasarkan id.
func (r *VoucherRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM vouchers WHERE id = $1::uuid`, id)
	if err != nil {
		return fmt.Errorf("hapus voucher: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound("voucher")
	}
	return nil
}

// IncrementUsed menambah penghitung pemakaian voucher.
func (r *VoucherRepository) IncrementUsed(ctx context.Context, id string) error {
	const query = `UPDATE vouchers SET used_count = used_count + 1, updated_at = now() WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("tambah pemakaian voucher: %w", err)
	}
	return nil
}
