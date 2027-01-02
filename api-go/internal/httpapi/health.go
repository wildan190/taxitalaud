package httpapi

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// healthz melaporkan bahwa proses server hidup sekaligus menandai kondisi
// dependensi inti (PostgreSQL/Redis). Respons selalu 200 agar container tidak
// dianggap mati/berhenti saat salah satu dependensi sedang terganggu — kondisi
// itu ditandai `status: "degraded"` alih-alih memicu restart (yang akan
// membuat masalah makin parah). Pemeriksaan ketat ada di readyz (503).
func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	checks := readyChecks{Postgres: "ok", Redis: "ok"}
	if err := s.deps.DB.PingContext(ctx); err != nil {
		checks.Postgres = "error"
	}
	if err := s.deps.Redis.Ping(ctx).Err(); err != nil {
		checks.Redis = "error"
	}

	status := "ok"
	if checks.Postgres != "ok" || checks.Redis != "ok" {
		status = "degraded"
	}

	httpx.JSON(w, r, http.StatusOK, healthResponse{
		Status:  status,
		App:     appName,
		Version: Version,
		Env:     string(s.deps.Config.AppEnv),
		Checks:  checks,
		Time:    time.Now().UTC(),
	})
}

// readyz memeriksa kesiapan dependensi inti (PostgreSQL dan Redis).
func (s *server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	checks := readyChecks{Postgres: "ok", Redis: "ok"}
	status := "ready"
	code := http.StatusOK

	if err := s.deps.DB.PingContext(ctx); err != nil {
		checks.Postgres = "error"
	}
	if err := s.deps.Redis.Ping(ctx).Err(); err != nil {
		checks.Redis = "error"
	}
	if checks.Postgres != "ok" || checks.Redis != "ok" {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	httpx.JSON(w, r, code, readyResponse{
		Status:               status,
		Checks:               checks,
		WebsocketConnections: s.deps.Hub.Connections(),
		Time:                 time.Now().UTC(),
	})
}

// authUser mengambil identitas pemanggil dari konteks. Middleware autentikasi
// menjamin keberadaannya pada rute terproteksi.
func authUser(r *http.Request) domain.AuthUser {
	user, _ := httpx.AuthUserFrom(r.Context())
	return user
}

// queryString mengambil satu parameter kueri yang sudah dirapikan.
func queryString(r *http.Request, key string) string {
	return strings.TrimSpace(r.URL.Query().Get(key))
}

// upperOrEmpty mengambil parameter kueri lalu mengubahnya menjadi huruf besar.
func upperOrEmpty(r *http.Request, key string) string {
	return strings.ToUpper(queryString(r, key))
}

// decodeOptional membaca body JSON bila ada. Body kosong dianggap sah agar
// endpoint dengan requestBody opsional tetap dapat dipanggil tanpa isi.
func decodeOptional(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, httpx.MaxBodyBytes+1))
	if err != nil {
		return domain.ErrValidation("body request tidak dapat dibaca")
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	if strings.TrimSpace(string(body)) == "" {
		return nil
	}
	return httpx.Decode(r, dst)
}

// queryInt mengambil parameter kueri bilangan bulat dengan batas atas opsional.
func queryInt(r *http.Request, key string, fallback, max int) int {
	raw := queryString(r, key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	if value < 0 {
		return fallback
	}
	if max > 0 && value > max {
		return max
	}
	return value
}

// queryFloat mengambil parameter kueri pecahan dengan nilai cadangan.
func queryFloat(r *http.Request, key string, fallback float64) float64 {
	raw := queryString(r, key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return value
}

// queryBool mengambil parameter kueri boolean.
func queryBool(r *http.Request, key string) bool {
	raw := queryString(r, key)
	if raw == "" {
		return false
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false
	}
	return value
}

// queryList memecah parameter kueri berkoma menjadi potongan tanpa spasi kosong.
func queryList(r *http.Request, key string) []string {
	raw := queryString(r, key)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// parseNear mengurai koordinat berbentuk "lat,lng".
func parseNear(raw string) (domain.GeoPoint, error) {
	parts := strings.Split(raw, ",")
	if len(parts) != 2 {
		return domain.GeoPoint{}, domain.ErrValidation("format near harus lat,lng")
	}
	lat, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return domain.GeoPoint{}, domain.ErrValidation("format near harus lat,lng")
	}
	lng, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return domain.GeoPoint{}, domain.ErrValidation("format near harus lat,lng")
	}
	point := domain.GeoPoint{Lat: lat, Lng: lng}
	if !point.Valid() {
		return domain.GeoPoint{}, domain.ErrValidation("koordinat near tidak valid")
	}
	return point, nil
}
