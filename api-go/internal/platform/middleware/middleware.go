// Package middleware memuat middleware HTTP lintas fitur.
package middleware

import (
	"bufio"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// RequestID menyematkan identitas permintaan pada konteks dan response.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.Header.Get("X-Request-Id"))
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(httpx.WithRequestID(r.Context(), id)))
	})
}

// Recoverer menangkap panic agar server tetap hidup dan klien menerima JSON.
func Recoverer(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					if rec == http.ErrAbortHandler {
						panic(rec)
					}
					log.ErrorContext(r.Context(), "panic tertangkap",
						"panic", rec,
						"path", r.URL.Path,
						"request_id", httpx.RequestID(r.Context()),
					)
					httpx.JSON(w, r, http.StatusInternalServerError, httpx.ErrorResponse{
						Code:      "INTERNAL_ERROR",
						Message:   "terjadi kesalahan internal",
						RequestID: httpx.RequestID(r.Context()),
					})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Logger mencatat setiap permintaan dalam bentuk terstruktur.
func Logger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(recorder, r)

			attrs := []any{
				"method", r.Method,
				"path", r.URL.Path,
				"status", recorder.status,
				"duration_ms", time.Since(started).Milliseconds(),
				"request_id", httpx.RequestID(r.Context()),
				"bytes", recorder.bytes,
			}
			if user, ok := httpx.AuthUserFrom(r.Context()); ok {
				attrs = append(attrs, "user_id", user.ID, "role", user.ActiveRole)
			}
			switch {
			case recorder.status >= 500:
				log.ErrorContext(r.Context(), "permintaan gagal", attrs...)
			case recorder.status >= 400:
				log.WarnContext(r.Context(), "permintaan ditolak", attrs...)
			default:
				log.InfoContext(r.Context(), "permintaan selesai", attrs...)
			}
		})
	}
}

// allowedHeaders adalah header yang boleh dikirim klien pada preflight CORS.
var allowedHeaders = []string{
	"Accept", "Authorization", "Content-Type", "Idempotency-Key",
	"X-Request-Id", "X-Client-Version", "X-Client-Platform",
}

// CORS membatasi asal permintaan sesuai daftar yang diizinkan.
func CORS(origins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(origins))
	allowAll := false
	for _, origin := range origins {
		if origin == "*" {
			allowAll = true
		}
		allowed[origin] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				if _, ok := allowed[origin]; ok || allowAll {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Vary", "Origin")
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
			}
			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ","))
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders menambahkan header keamanan dasar.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// MaxBody membatasi ukuran body request.
func MaxBody(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// DocsBasicAuth melindungi halaman /docs dengan basic auth.
func DocsBasicAuth(user, pass string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			givenUser, givenPass, ok := r.BasicAuth()
			if !ok ||
				subtle.ConstantTimeCompare([]byte(givenUser), []byte(user)) != 1 ||
				subtle.ConstantTimeCompare([]byte(givenPass), []byte(pass)) != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="taxi-talaud-docs"`)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// statusRecorder merekam status dan ukuran response.
// Hijack dan Flush diteruskan agar WebSocket serta SSE tetap bekerja.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.wroteHeader {
		return
	}
	s.status = code
	s.wroteHeader = true
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if !s.wroteHeader {
		s.WriteHeader(http.StatusOK)
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// Unwrap memungkinkan http.ResponseController menjangkau writer asli.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Flush meneruskan flush untuk streaming.
func (s *statusRecorder) Flush() {
	if flusher, ok := s.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack meneruskan hijack agar upgrade WebSocket berhasil.
func (s *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := s.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("response writer tidak mendukung hijack")
	}
	s.wroteHeader = true
	return hijacker.Hijack()
}
