package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// PricingRepository menyimpan konfigurasi tarif pada PostgreSQL.
type PricingRepository struct {
	db *sql.DB
}

// NewPricingRepository membuat penyimpanan konfigurasi tarif baru.
func NewPricingRepository(db *sql.DB) *PricingRepository {
	return &PricingRepository{db: db}
}

var _ domain.PricingRepository = (*PricingRepository)(nil)

const pricingColumns = `id::text, vehicle_type, base_fare, per_km, per_minute, minimum_fare,
	surge_multiplier::float8, cancel_fee, active, COALESCE(updated_by::text, ''), updated_at`

// scanPricing memetakan satu baris tabel pricing menjadi entitas domain.
func scanPricing(row interface{ Scan(dest ...any) error }) (*domain.Pricing, error) {
	var pricing domain.Pricing
	if err := row.Scan(
		&pricing.ID, &pricing.VehicleType, &pricing.BaseFare, &pricing.PerKM, &pricing.PerMinute,
		&pricing.MinimumFare, &pricing.SurgeMultiplier, &pricing.CancelFee, &pricing.Active,
		&pricing.UpdatedBy, &pricing.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &pricing, nil
}

// List mengambil seluruh konfigurasi tarif, dapat dibatasi hanya yang aktif.
func (r *PricingRepository) List(ctx context.Context, activeOnly bool) ([]domain.Pricing, error) {
	query := `SELECT ` + pricingColumns + ` FROM pricing`
	if activeOnly {
		query += ` WHERE active`
	}
	query += ` ORDER BY vehicle_type`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("daftar pricing: %w", err)
	}
	defer func() { _ = rows.Close() }()

	pricings := make([]domain.Pricing, 0)
	for rows.Next() {
		pricing, err := scanPricing(rows)
		if err != nil {
			return nil, fmt.Errorf("baca pricing: %w", err)
		}
		pricings = append(pricings, *pricing)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi pricing: %w", err)
	}
	return pricings, nil
}

// ByVehicleType mengambil konfigurasi tarif berdasarkan jenis kendaraan.
func (r *PricingRepository) ByVehicleType(ctx context.Context, v domain.VehicleType) (*domain.Pricing, error) {
	query := `SELECT ` + pricingColumns + ` FROM pricing WHERE vehicle_type = $1`
	pricing, err := scanPricing(r.db.QueryRowContext(ctx, query, string(v)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("pricing")
	}
	if err != nil {
		return nil, fmt.Errorf("baca pricing: %w", err)
	}
	return pricing, nil
}

// Upsert menyisipkan atau memperbarui konfigurasi tarif per jenis kendaraan.
func (r *PricingRepository) Upsert(ctx context.Context, p *domain.Pricing) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO pricing (id, vehicle_type, base_fare, per_km, per_minute, minimum_fare,
			surge_multiplier, cancel_fee, active, updated_by, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, '')::uuid, now())
		ON CONFLICT (vehicle_type) DO UPDATE SET
			base_fare        = EXCLUDED.base_fare,
			per_km           = EXCLUDED.per_km,
			per_minute       = EXCLUDED.per_minute,
			minimum_fare     = EXCLUDED.minimum_fare,
			surge_multiplier = EXCLUDED.surge_multiplier,
			cancel_fee       = EXCLUDED.cancel_fee,
			active           = EXCLUDED.active,
			updated_by       = EXCLUDED.updated_by,
			updated_at       = now()`
	if _, err := r.db.ExecContext(ctx, query,
		p.ID, string(p.VehicleType), p.BaseFare, p.PerKM, p.PerMinute, p.MinimumFare,
		p.SurgeMultiplier, p.CancelFee, p.Active, p.UpdatedBy,
	); err != nil {
		return fmt.Errorf("simpan pricing: %w", err)
	}
	return nil
}
