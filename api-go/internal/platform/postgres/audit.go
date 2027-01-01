package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// AuditRepository menyimpan catatan audit admin pada PostgreSQL.
type AuditRepository struct {
	db *sql.DB
}

// NewAuditRepository membuat penyimpanan catatan audit baru.
func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

var _ domain.AuditRepository = (*AuditRepository)(nil)

const auditColumns = `id, COALESCE(actor_id::text, ''), actor_role, action, entity, entity_id,
	before, after, ip, user_agent, created_at`

// scanAuditEntry memetakan satu baris tabel audit_logs menjadi entitas domain.
func scanAuditEntry(row interface{ Scan(dest ...any) error }) (*domain.AuditEntry, error) {
	var (
		entry  domain.AuditEntry
		before []byte
		after  []byte
	)
	if err := row.Scan(
		&entry.ID, &entry.ActorID, &entry.ActorRole, &entry.Action,
		&entry.Entity, &entry.EntityID, &before, &after, &entry.IP, &entry.UserAgent,
		&entry.CreatedAt,
	); err != nil {
		return nil, err
	}
	if len(before) > 0 {
		if err := json.Unmarshal(before, &entry.Before); err != nil {
			return nil, fmt.Errorf("urai audit before: %w", err)
		}
	}
	if len(after) > 0 {
		if err := json.Unmarshal(after, &entry.After); err != nil {
			return nil, fmt.Errorf("urai audit after: %w", err)
		}
	}
	return &entry, nil
}

// jsonOrNil menghasilkan string JSON, atau nil bila peta kosong (kolom jadi NULL).
func jsonOrNil(value map[string]any) (any, error) {
	if value == nil {
		return nil, nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return string(data), nil
}

// Add menyimpan satu catatan audit.
func (r *AuditRepository) Add(ctx context.Context, entry *domain.AuditEntry) error {
	before, err := jsonOrNil(entry.Before)
	if err != nil {
		return fmt.Errorf("urai audit before: %w", err)
	}
	after, err := jsonOrNil(entry.After)
	if err != nil {
		return fmt.Errorf("urai audit after: %w", err)
	}

	const query = `
		INSERT INTO audit_logs (actor_id, actor_role, action, entity, entity_id, before, after, ip, user_agent)
		VALUES (NULLIF($1, '')::uuid, $2, $3, $4, $5, $6::jsonb, $7::jsonb, $8, $9)
		RETURNING id, created_at`
	if err := r.db.QueryRowContext(ctx, query,
		entry.ActorID, entry.ActorRole, entry.Action, entry.Entity, entry.EntityID,
		before, after, entry.IP, entry.UserAgent,
	).Scan(&entry.ID, &entry.CreatedAt); err != nil {
		return fmt.Errorf("simpan audit log: %w", err)
	}
	return nil
}

// List mengambil catatan audit beserta total baris yang cocok.
func (r *AuditRepository) List(ctx context.Context, entity, entityID string, limit, offset int) ([]domain.AuditEntry, int, error) {
	conditions := []string{"TRUE"}
	args := make([]any, 0, 2)

	if strings.TrimSpace(entity) != "" {
		args = append(args, entity)
		conditions = append(conditions, fmt.Sprintf("entity = $%d", len(args)))
	}
	if strings.TrimSpace(entityID) != "" {
		args = append(args, entityID)
		conditions = append(conditions, fmt.Sprintf("entity_id = $%d", len(args)))
	}
	where := " WHERE " + strings.Join(conditions, " AND ")

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung audit log: %w", err)
	}

	query := `SELECT ` + auditColumns + ` FROM audit_logs` + where +
		fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	listArgs := append(append([]any{}, args...), limit, offset)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar audit log: %w", err)
	}
	defer func() { _ = rows.Close() }()

	entries := make([]domain.AuditEntry, 0)
	for rows.Next() {
		entry, err := scanAuditEntry(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("baca audit log: %w", err)
		}
		entries = append(entries, *entry)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterasi audit log: %w", err)
	}
	return entries, total, nil
}
