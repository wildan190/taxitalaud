package postgres

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

// pgArray mengubah daftar string menjadi literal array PostgreSQL, mis. {"A","B"}.
// Tanda kutip ganda dan garis miring dibiarkan di-escape agar nilai tetap utuh.
func pgArray(items []string) string {
	var builder strings.Builder
	builder.WriteByte('{')
	for index, item := range items {
		if index > 0 {
			builder.WriteByte(',')
		}
		escaped := strings.ReplaceAll(item, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		builder.WriteByte('"')
		builder.WriteString(escaped)
		builder.WriteByte('"')
	}
	builder.WriteByte('}')
	return builder.String()
}

// nullTimePtr mengubah sql.NullTime menjadi *time.Time agar dapat dipakai
// pada field domain yang bertipe pointer.
func nullTimePtr(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	moment := value.Time
	return &moment
}

// splitCSV memecah hasil array_to_string menjadi potongan tanpa spasi kosong.
func splitCSV(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			out = append(out, value)
		}
	}
	return out
}

// jsonMapOrEmpty menghasilkan string JSONB dari peta, default "{}" untuk peta kosong.
func jsonMapOrEmpty(value map[string]any) string {
	if len(value) == 0 {
		return "{}"
	}
	data, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(data)
}
