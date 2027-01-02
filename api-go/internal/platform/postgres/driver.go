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

// DriverRepository menyimpan profil driver pada PostgreSQL.
type DriverRepository struct {
	db *sql.DB
}

// NewDriverRepository membuat penyimpanan profil driver baru.
func NewDriverRepository(db *sql.DB) *DriverRepository {
	return &DriverRepository{db: db}
}

var _ domain.DriverRepository = (*DriverRepository)(nil)

// driverSelect selalu menyambung users agar nama dan telepon ikut terisi.
const driverSelect = `
SELECT d.user_id::text, u.full_name, COALESCE(u.phone, ''), d.license_number, d.vehicle_type,
       d.vehicle_plate, d.vehicle_brand, d.vehicle_color, d.can_serve_delivery, d.status, d.is_online,
       d.rating::float8, d.rating_count, d.total_trips, d.last_lat, d.last_lng, d.last_location_at,
       d.created_at, d.updated_at
FROM drivers d
JOIN users u ON u.id = d.user_id`

// scanDriver memetakan satu baris join drivers+users menjadi entitas domain.
func scanDriver(row interface{ Scan(dest ...any) error }) (*domain.Driver, error) {
	var (
		driver    domain.Driver
		lastLat   sql.NullFloat64
		lastLng   sql.NullFloat64
		lastLocAt sql.NullTime
	)
	if err := row.Scan(
		&driver.UserID, &driver.FullName, &driver.Phone, &driver.LicenseNumber, &driver.VehicleType,
		&driver.VehiclePlate, &driver.VehicleBrand, &driver.VehicleColor, &driver.CanServeDelivery, &driver.Status, &driver.IsOnline,
		&driver.Rating, &driver.RatingCount, &driver.TotalTrips, &lastLat, &lastLng, &lastLocAt,
		&driver.CreatedAt, &driver.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if lastLat.Valid && lastLng.Valid && !(lastLat.Float64 == 0 && lastLng.Float64 == 0) {
		driver.LastPoint = &domain.GeoPoint{Lat: lastLat.Float64, Lng: lastLng.Float64}
		driver.LastLocationAt = nullTimePtr(lastLocAt)
	}
	return &driver, nil
}

// driverStatusStrings mengubah daftar status driver menjadi string.
func driverStatusStrings(statuses []domain.DriverStatus) []string {
	out := make([]string, 0, len(statuses))
	for _, status := range statuses {
		out = append(out, string(status))
	}
	return out
}

// Upsert menyisipkan atau memperbarui profil driver milik satu akun.
func (r *DriverRepository) Upsert(ctx context.Context, d *domain.Driver) error {
	const query = `
		INSERT INTO drivers (user_id, license_number, vehicle_type, vehicle_plate, vehicle_brand, vehicle_color, can_serve_delivery, status)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, COALESCE(NULLIF($8, ''), 'PENDING'))
		ON CONFLICT (user_id) DO UPDATE SET
			license_number     = EXCLUDED.license_number,
			vehicle_type       = EXCLUDED.vehicle_type,
			vehicle_plate      = EXCLUDED.vehicle_plate,
			vehicle_brand      = EXCLUDED.vehicle_brand,
			vehicle_color      = EXCLUDED.vehicle_color,
			can_serve_delivery = EXCLUDED.can_serve_delivery,
			status             = EXCLUDED.status,
			updated_at         = now()`
	if _, err := r.db.ExecContext(ctx, query,
		d.UserID, d.LicenseNumber, string(d.VehicleType), d.VehiclePlate,
		d.VehicleBrand, d.VehicleColor, d.CanServeDelivery, string(d.Status),
	); err != nil {
		return fmt.Errorf("simpan driver: %w", err)
	}
	return nil
}

// ByID mengambil profil driver berdasarkan id akun.
func (r *DriverRepository) ByID(ctx context.Context, userID string) (*domain.Driver, error) {
	query := driverSelect + ` WHERE d.user_id = $1::uuid`
	driver, err := scanDriver(r.db.QueryRowContext(ctx, query, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound("driver")
	}
	if err != nil {
		return nil, fmt.Errorf("baca driver: %w", err)
	}
	return driver, nil
}

// List mengambil daftar driver beserta total baris yang cocok.
func (r *DriverRepository) List(ctx context.Context, f domain.DriverFilter) ([]domain.Driver, int, error) {
	conditions := []string{"TRUE"}
	args := make([]any, 0, 4)

	if len(f.Status) > 0 {
		args = append(args, pgArray(driverStatusStrings(f.Status)))
		conditions = append(conditions, fmt.Sprintf("d.status = ANY($%d::text[])", len(args)))
	}
	if f.VehicleType != nil {
		args = append(args, string(*f.VehicleType))
		conditions = append(conditions, fmt.Sprintf("d.vehicle_type = $%d", len(args)))
	}
	if query := strings.TrimSpace(f.Query); query != "" {
		args = append(args, "%"+query+"%")
		conditions = append(conditions, fmt.Sprintf(
			"(u.full_name ILIKE $%d OR COALESCE(u.phone, '') ILIKE $%d OR d.vehicle_plate ILIKE $%d)",
			len(args), len(args), len(args)))
	}
	if f.OnlineOnly {
		conditions = append(conditions, "d.is_online")
	}
	where := " WHERE " + strings.Join(conditions, " AND ")

	var total int
	countQuery := `SELECT COUNT(*) FROM drivers d JOIN users u ON u.id = d.user_id` + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung driver: %w", err)
	}

	listQuery := driverSelect + where +
		fmt.Sprintf(" ORDER BY d.created_at DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	listArgs := append(append([]any{}, args...), f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar driver: %w", err)
	}
	defer func() { _ = rows.Close() }()

	drivers := make([]domain.Driver, 0)
	for rows.Next() {
		driver, err := scanDriver(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("baca driver: %w", err)
		}
		drivers = append(drivers, *driver)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi driver: %w", err)
	}
	return drivers, total, nil
}

// SetStatus mengubah status verifikasi driver.
func (r *DriverRepository) SetStatus(ctx context.Context, userID string, status domain.DriverStatus) error {
	const query = `UPDATE drivers SET status = $2, updated_at = now() WHERE user_id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, userID, string(status)); err != nil {
		return fmt.Errorf("ubah status driver: %w", err)
	}
	return nil
}

// SetOnline mengubah tanda online driver.
func (r *DriverRepository) SetOnline(ctx context.Context, userID string, online bool) error {
	const query = `UPDATE drivers SET is_online = $2, updated_at = now() WHERE user_id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, userID, online); err != nil {
		return fmt.Errorf("ubah status online driver: %w", err)
	}
	return nil
}

// UpdateLocation menyimpan posisi terakhir driver.
func (r *DriverRepository) UpdateLocation(ctx context.Context, userID string, p domain.GeoPoint, at time.Time) error {
	const query = `
		UPDATE drivers
		SET last_lat = $2, last_lng = $3, last_location_at = $4, updated_at = now()
		WHERE user_id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, userID, p.Lat, p.Lng, at); err != nil {
		return fmt.Errorf("simpan lokasi driver: %w", err)
	}
	return nil
}

// IncrementTrips menambah penghitung jumlah trip driver.
func (r *DriverRepository) IncrementTrips(ctx context.Context, userID string) error {
	const query = `UPDATE drivers SET total_trips = total_trips + 1, updated_at = now() WHERE user_id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, userID); err != nil {
		return fmt.Errorf("tambah jumlah trip driver: %w", err)
	}
	return nil
}

// Summary menghitung agregat driver untuk dashboard admin dalam satu kueri.
func (r *DriverRepository) Summary(ctx context.Context) (domain.DriverSummary, error) {
	const query = `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE status = 'PENDING'),
		       COUNT(*) FILTER (WHERE status = 'APPROVED'),
		       COUNT(*) FILTER (WHERE status = 'REJECTED'),
		       COUNT(*) FILTER (WHERE is_online)
		FROM drivers`
	var summary domain.DriverSummary
	if err := r.db.QueryRowContext(ctx, query).Scan(
		&summary.Total, &summary.Pending, &summary.Approved, &summary.Rejected, &summary.Online,
	); err != nil {
		return domain.DriverSummary{}, fmt.Errorf("ringkasan driver: %w", err)
	}
	return summary, nil
}

const driverDocumentColumns = `id::text, driver_id::text, doc_type, file_url, status, note,
	COALESCE(reviewed_by::text, ''), reviewed_at, created_at`

// scanDriverDocument memetakan satu baris driver_documents menjadi entitas domain.
func scanDriverDocument(row interface{ Scan(dest ...any) error }) (*domain.DriverDocument, error) {
	var (
		doc        domain.DriverDocument
		reviewedAt sql.NullTime
	)
	if err := row.Scan(
		&doc.ID, &doc.DriverID, &doc.DocType, &doc.FileURL, &doc.Status,
		&doc.Note, &doc.ReviewedBy, &reviewedAt, &doc.CreatedAt,
	); err != nil {
		return nil, err
	}
	doc.ReviewedAt = nullTimePtr(reviewedAt)
	return &doc, nil
}

// Documents mengambil seluruh berkas verifikasi milik driver.
func (r *DriverRepository) Documents(ctx context.Context, userID string) ([]domain.DriverDocument, error) {
	query := `SELECT ` + driverDocumentColumns +
		` FROM driver_documents WHERE driver_id = $1::uuid ORDER BY created_at DESC`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("daftar dokumen driver: %w", err)
	}
	defer func() { _ = rows.Close() }()

	documents := make([]domain.DriverDocument, 0)
	for rows.Next() {
		doc, err := scanDriverDocument(rows)
		if err != nil {
			return nil, fmt.Errorf("baca dokumen driver: %w", err)
		}
		documents = append(documents, *doc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi dokumen driver: %w", err)
	}
	return documents, nil
}

// CreateDocument menyimpan satu berkas verifikasi baru milik driver.
func (r *DriverRepository) CreateDocument(ctx context.Context, doc *domain.DriverDocument) error {
	if doc.ID == "" {
		doc.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO driver_documents (id, driver_id, doc_type, file_url, status, note)
		VALUES ($1::uuid, $2::uuid, $3, $4, COALESCE(NULLIF($5, ''), 'PENDING'), $6)
		RETURNING created_at`
	if err := r.db.QueryRowContext(ctx, query,
		doc.ID, doc.DriverID, string(doc.DocType), doc.FileURL, string(doc.Status), doc.Note,
	).Scan(&doc.CreatedAt); err != nil {
		return fmt.Errorf("simpan dokumen driver: %w", err)
	}
	return nil
}

// ReviewDocument mencatat hasil peninjauan admin atas berkas driver.
func (r *DriverRepository) ReviewDocument(ctx context.Context, docID string, status domain.DriverStatus, note, reviewerID string) error {
	const query = `
		UPDATE driver_documents
		SET status = $2, note = $3, reviewed_by = NULLIF($4, '')::uuid, reviewed_at = now()
		WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, docID, string(status), note, reviewerID); err != nil {
		return fmt.Errorf("tinjau dokumen driver: %w", err)
	}
	return nil
}
