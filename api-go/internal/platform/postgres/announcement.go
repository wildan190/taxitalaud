package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// AnnouncementRepository menyimpan pengumuman pada PostgreSQL.
type AnnouncementRepository struct {
	db *sql.DB
}

// NewAnnouncementRepository membuat penyimpanan pengumuman baru.
func NewAnnouncementRepository(db *sql.DB) *AnnouncementRepository {
	return &AnnouncementRepository{db: db}
}

var _ domain.AnnouncementRepository = (*AnnouncementRepository)(nil)

const announcementColumns = `id::text, title, body, audience, severity, active, published_at,
	COALESCE(created_by::text, ''), created_at`

// scanAnnouncement memetakan satu baris tabel announcements menjadi entitas domain.
func scanAnnouncement(row interface{ Scan(dest ...any) error }) (*domain.Announcement, error) {
	var announcement domain.Announcement
	if err := row.Scan(
		&announcement.ID, &announcement.Title, &announcement.Body, &announcement.Audience,
		&announcement.Severity, &announcement.Active, &announcement.PublishedAt,
		&announcement.CreatedBy, &announcement.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &announcement, nil
}

// List mengambil daftar pengumuman untuk satu audiensi.
func (r *AnnouncementRepository) List(ctx context.Context, audience string, activeOnly bool, limit int) ([]domain.Announcement, error) {
	conditions := []string{"TRUE"}
	args := make([]any, 0, 3)

	if strings.TrimSpace(audience) != "" {
		args = append(args, audience)
		conditions = append(conditions, fmt.Sprintf("(audience = $%d OR audience = 'ALL')", len(args)))
	}
	if activeOnly {
		conditions = append(conditions, "active")
	}
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit)

	query := `SELECT ` + announcementColumns + ` FROM announcements WHERE ` +
		strings.Join(conditions, " AND ") + fmt.Sprintf(" ORDER BY published_at DESC LIMIT $%d", len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("daftar pengumuman: %w", err)
	}
	defer func() { _ = rows.Close() }()

	announcements := make([]domain.Announcement, 0)
	for rows.Next() {
		announcement, err := scanAnnouncement(rows)
		if err != nil {
			return nil, fmt.Errorf("baca pengumuman: %w", err)
		}
		announcements = append(announcements, *announcement)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi pengumuman: %w", err)
	}
	return announcements, nil
}

// Create menyimpan pengumuman baru memakai UUID yang dibuat di sisi Go.
func (r *AnnouncementRepository) Create(ctx context.Context, a *domain.Announcement) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	const query = `
		INSERT INTO announcements (id, title, body, audience, severity, active, created_by)
		VALUES ($1::uuid, $2, $3, COALESCE(NULLIF($4, ''), 'ALL'), COALESCE(NULLIF($5, ''), 'INFO'),
		        $6, NULLIF($7, '')::uuid)
		RETURNING published_at, created_at`
	if err := r.db.QueryRowContext(ctx, query,
		a.ID, a.Title, a.Body, a.Audience, a.Severity, a.Active, a.CreatedBy,
	).Scan(&a.PublishedAt, &a.CreatedAt); err != nil {
		return fmt.Errorf("simpan pengumuman: %w", err)
	}
	return nil
}

// SetActive mengubah status aktif pengumuman.
func (r *AnnouncementRepository) SetActive(ctx context.Context, id string, active bool) error {
	const query = `UPDATE announcements SET active = $2 WHERE id = $1::uuid`
	if _, err := r.db.ExecContext(ctx, query, id, active); err != nil {
		return fmt.Errorf("ubah status pengumuman: %w", err)
	}
	return nil
}
