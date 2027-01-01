package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// POIRepository menyimpan titik penting Talaud pada PostgreSQL.
type POIRepository struct {
	db *sql.DB
}

// NewPOIRepository membuat penyimpanan titik penting baru.
func NewPOIRepository(db *sql.DB) *POIRepository {
	return &POIRepository{db: db}
}

var _ domain.POIRepository = (*POIRepository)(nil)

const poiColumns = `id::text, name, category, island, address, lat, lng, active, created_at`

// scanPOI memetakan satu baris tabel pois menjadi entitas domain.
func scanPOI(row interface{ Scan(dest ...any) error }) (*domain.POI, error) {
	var poi domain.POI
	if err := row.Scan(
		&poi.ID, &poi.Name, &poi.Category, &poi.Island, &poi.Address,
		&poi.Point.Lat, &poi.Point.Lng, &poi.Active, &poi.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &poi, nil
}

// List mengambil titik penting aktif dengan saringan pulau, kategori, dan nama.
func (r *POIRepository) List(ctx context.Context, island string, category domain.POICategory, query string, limit int) ([]domain.POI, error) {
	conditions := []string{"active"}
	args := make([]any, 0, 4)

	if strings.TrimSpace(island) != "" {
		args = append(args, island)
		conditions = append(conditions, fmt.Sprintf("island = $%d", len(args)))
	}
	if category != "" {
		args = append(args, string(category))
		conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)))
	}
	if q := strings.TrimSpace(query); q != "" {
		args = append(args, "%"+q+"%")
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", len(args)))
	}
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit)

	sqlQuery := `SELECT ` + poiColumns + ` FROM pois WHERE ` + strings.Join(conditions, " AND ") +
		fmt.Sprintf(" ORDER BY name LIMIT $%d", len(args))
	rows, err := r.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("daftar poi: %w", err)
	}
	defer func() { _ = rows.Close() }()

	pois := make([]domain.POI, 0)
	for rows.Next() {
		poi, err := scanPOI(rows)
		if err != nil {
			return nil, fmt.Errorf("baca poi: %w", err)
		}
		pois = append(pois, *poi)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi poi: %w", err)
	}
	return pois, nil
}

// Nearby mengambil titik penting dalam radius tertentu dari sebuah koordinat.
func (r *POIRepository) Nearby(ctx context.Context, center domain.GeoPoint, radiusKM float64, limit int) ([]domain.POI, error) {
	if limit <= 0 {
		limit = 20
	}
	const query = `
		SELECT ` + poiColumns + `
		FROM pois
		WHERE active
		  AND ST_DWithin(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		ORDER BY ST_Distance(location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography)
		LIMIT $4`
	rows, err := r.db.QueryContext(ctx, query, center.Lng, center.Lat, radiusKM*1000, limit)
	if err != nil {
		return nil, fmt.Errorf("daftar poi terdekat: %w", err)
	}
	defer func() { _ = rows.Close() }()

	pois := make([]domain.POI, 0)
	for rows.Next() {
		poi, err := scanPOI(rows)
		if err != nil {
			return nil, fmt.Errorf("baca poi: %w", err)
		}
		pois = append(pois, *poi)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi poi: %w", err)
	}
	return pois, nil
}

// UpsertMany menyisipkan banyak titik penting yang belum ada (dijaga nama+pulau).
func (r *POIRepository) UpsertMany(ctx context.Context, pois []domain.POI) (int, error) {
	const query = `
		INSERT INTO pois (id, name, category, island, address, lat, lng, location, active)
		SELECT $1::uuid, $2, $3, $4, $5, $6, $7,
		       ST_SetSRID(ST_MakePoint($7, $6), 4326)::geography, true
		WHERE NOT EXISTS (
			SELECT 1 FROM pois WHERE name = $2 AND island = $4
		)`

	inserted := 0
	for index := range pois {
		poi := &pois[index]
		if poi.ID == "" {
			poi.ID = uuid.NewString()
		}
		result, err := r.db.ExecContext(ctx, query,
			poi.ID, poi.Name, string(poi.Category), poi.Island, poi.Address, poi.Point.Lat, poi.Point.Lng)
		if err != nil {
			return inserted, fmt.Errorf("simpan poi: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return inserted, err
		}
		inserted += int(affected)
	}
	return inserted, nil
}

// Islands mengambil daftar pulau unik yang memiliki titik penting aktif.
func (r *POIRepository) Islands(ctx context.Context) ([]string, error) {
	const query = `SELECT DISTINCT island FROM pois WHERE active ORDER BY island`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("daftar pulau poi: %w", err)
	}
	defer func() { _ = rows.Close() }()

	islands := make([]string, 0)
	for rows.Next() {
		var island string
		if err := rows.Scan(&island); err != nil {
			return nil, fmt.Errorf("baca pulau poi: %w", err)
		}
		islands = append(islands, island)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi pulau poi: %w", err)
	}
	return islands, nil
}

// ListAll mengambil titik penting (termasuk yang nonaktif) untuk panel admin
// dengan paginasi. Mengembalikan baris halaman dan total keseluruhan.
func (r *POIRepository) ListAll(ctx context.Context, limit, offset int) ([]domain.POI, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pois`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung poi: %w", err)
	}

	const query = `SELECT ` + poiColumns + ` FROM pois ORDER BY name LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar poi: %w", err)
	}
	defer func() { _ = rows.Close() }()

	pois := make([]domain.POI, 0)
	for rows.Next() {
		poi, err := scanPOI(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("baca poi: %w", err)
		}
		pois = append(pois, *poi)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi poi: %w", err)
	}
	return pois, total, nil
}

// Create menyimpan titik penting baru.
func (r *POIRepository) Create(ctx context.Context, poi *domain.POI) error {
	if poi.ID == "" {
		poi.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO pois (id, name, category, island, address, lat, lng, location, active)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7,
		        ST_SetSRID(ST_MakePoint($7, $6), 4326)::geography, $8)
		RETURNING created_at`
	if err := r.db.QueryRowContext(ctx, query,
		poi.ID, poi.Name, string(poi.Category), poi.Island, poi.Address,
		poi.Point.Lat, poi.Point.Lng, poi.Active,
	).Scan(&poi.CreatedAt); err != nil {
		return fmt.Errorf("simpan poi: %w", err)
	}
	return nil
}

// Update mengubah titik penting yang sudah ada.
func (r *POIRepository) Update(ctx context.Context, poi *domain.POI) error {
	const query = `
		UPDATE pois
		SET name = $2, category = $3, island = $4, address = $5,
		    lat = $6, lng = $7,
		    location = ST_SetSRID(ST_MakePoint($7, $6), 4326)::geography,
		    active = $8
		WHERE id = $1::uuid`
	result, err := r.db.ExecContext(ctx, query,
		poi.ID, poi.Name, string(poi.Category), poi.Island, poi.Address,
		poi.Point.Lat, poi.Point.Lng, poi.Active)
	if err != nil {
		return fmt.Errorf("ubah poi: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound("poi")
	}
	return nil
}

// Delete menghapus titik penting berdasarkan id.
func (r *POIRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM pois WHERE id = $1::uuid`, id)
	if err != nil {
		return fmt.Errorf("hapus poi: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound("poi")
	}
	return nil
}
