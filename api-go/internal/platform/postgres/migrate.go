package postgres

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strings"
)

const migrationTableDDL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    TEXT PRIMARY KEY,
    checksum   TEXT        NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

// Migrate menjalankan seluruh berkas *.up.sql yang belum pernah diterapkan.
// Versi migrasi dicatat pada tabel schema_migrations beserta checksum isi berkas
// sehingga perubahan pada migrasi yang sudah dijalankan dapat terdeteksi.
func Migrate(ctx context.Context, db *sql.DB, fsys fs.FS, log *slog.Logger) error {
	if _, err := db.ExecContext(ctx, migrationTableDDL); err != nil {
		return fmt.Errorf("siapkan tabel schema_migrations: %w", err)
	}

	applied, err := appliedMigrations(ctx, db)
	if err != nil {
		return err
	}

	entries, err := fs.Glob(fsys, "*.up.sql")
	if err != nil {
		return fmt.Errorf("baca berkas migrasi: %w", err)
	}
	sort.Strings(entries)

	for _, name := range entries {
		version := strings.TrimSuffix(name, ".up.sql")
		content, err := fs.ReadFile(fsys, name)
		if err != nil {
			return fmt.Errorf("baca migrasi %s: %w", name, err)
		}
		sum := checksum(content)

		if prev, ok := applied[version]; ok {
			if prev != sum {
				return fmt.Errorf(
					"migrasi %s sudah diterapkan namun isinya berubah (checksum %s != %s); "+
						"buat migrasi baru alih-alih mengubah yang lama",
					version, prev, sum)
			}
			continue
		}

		if err := applyMigration(ctx, db, version, sum, string(content)); err != nil {
			return err
		}
		log.Info("migrasi diterapkan", "version", version)
	}
	return nil
}

func appliedMigrations(ctx context.Context, db *sql.DB) (map[string]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT version, checksum FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("baca schema_migrations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	applied := map[string]string{}
	for rows.Next() {
		var version, sum string
		if err := rows.Scan(&version, &sum); err != nil {
			return nil, err
		}
		applied[version] = sum
	}
	return applied, rows.Err()
}

func applyMigration(ctx context.Context, db *sql.DB, version, sum, body string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi migrasi %s: %w", version, err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, body); err != nil {
		return fmt.Errorf("jalankan migrasi %s: %w", version, err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, checksum) VALUES ($1, $2)`, version, sum); err != nil {
		return fmt.Errorf("catat migrasi %s: %w", version, err)
	}
	return tx.Commit()
}

func checksum(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
