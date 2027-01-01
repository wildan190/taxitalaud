package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// KeyFunc menentukan kunci pembatas laju untuk sebuah permintaan.
type KeyFunc func(r *http.Request) string

// RateLimitByUser membatasi berdasarkan akun bila tersedia, jika tidak berdasarkan IP.
func RateLimitByUser(r *http.Request) string {
	if user, ok := httpx.AuthUserFrom(r.Context()); ok {
		return "user:" + user.ID
	}
	return "ip:" + ClientIP(r)
}

// RateLimitByIP selalu memakai alamat IP klien.
func RateLimitByIP(r *http.Request) string {
	return "ip:" + ClientIP(r)
}

// ClientIP mengambil alamat IP klien dengan menghormati reverse proxy.
func ClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		for _, part := range strings.Split(forwarded, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				return trimmed
			}
		}
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-Ip")); realIP != "" {
		return realIP
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// RateLimit menolak permintaan yang melebihi kuota.
func RateLimit(limiter domain.RateLimiter, prefix string, limit int, window time.Duration, keyFn KeyFunc) func(http.Handler) http.Handler {
	if keyFn == nil {
		keyFn = RateLimitByIP
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := "ratelimit:" + prefix + ":" + keyFn(r)
			allowed, remaining, err := limiter.Allow(r.Context(), key, limit, window)
			if err != nil {
				// Kegagalan Redis tidak boleh mematikan layanan.
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(window.Seconds())))
				httpx.Error(w, r, domain.ErrRateLimited())
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
