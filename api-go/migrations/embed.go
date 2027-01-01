// Package migrations menyimpan berkas SQL migrasi yang di-embed ke binary API.
package migrations

import "embed"

// Files berisi seluruh berkas migrasi *.up.sql yang dieksekusi berurutan.
//
//go:embed *.sql
var Files embed.FS
