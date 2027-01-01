package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// getString membaca variabel environment sebagai string; mengembalikan fallback
// bila tidak diset atau hanya berisi spasi.
func getString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

// getInt membaca variabel environment sebagai bilangan bulat; mengembalikan
// fallback bila kosong, atau error bila nilainya tidak valid.
func getInt(key string, fallback int) (int, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("env %s harus berupa angka: %w", key, err)
	}
	return value, nil
}

// getFloat membaca variabel environment sebagai bilangan pecahan; mengembalikan
// fallback bila kosong, atau error bila nilainya tidak valid.
func getFloat(key string, fallback float64) (float64, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0, fmt.Errorf("env %s harus berupa angka: %w", key, err)
	}
	return value, nil
}

// getBool membaca variabel environment sebagai boolean; mengembalikan fallback
// bila kosong maupun bila nilainya tidak dapat diparse.
func getBool(key string, fallback bool) bool {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

// getDuration membaca variabel environment sebagai durasi (contoh 30m, 24h);
// mengembalikan fallback bila kosong, atau error bila nilainya tidak valid.
func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("env %s harus berupa durasi (contoh 30m, 24h): %w", key, err)
	}
	return value, nil
}

// getStringSlice membaca variabel environment sebagai daftar string yang
// dipisahkan koma; mengembalikan fallback bila kosong atau tidak ada item valid.
func getStringSlice(key string, fallback []string) []string {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}
