package middleware

import (
	"net/http"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// TokenVerifier memverifikasi access token dan mengembalikan identitas pemiliknya.
// Implementasinya disediakan package auth.
type TokenVerifier interface {
	Verify(accessToken string) (domain.AuthUser, error)
}

// Authenticate membaca bearer token dan menyimpan identitas pada konteks.
func Authenticate(verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				httpx.Error(w, r, domain.ErrUnauthorized("header Authorization wajib diisi"))
				return
			}
			user, err := verifier.Verify(token)
			if err != nil {
				httpx.Error(w, r, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(httpx.WithAuthUser(r.Context(), user)))
		})
	}
}

// RequireRole memastikan peran aktif pemanggil termasuk salah satu peran yang diizinkan.
func RequireRole(roles ...domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := httpx.AuthUserFrom(r.Context())
			if !ok {
				httpx.Error(w, r, domain.ErrUnauthorized("sesi tidak ditemukan"))
				return
			}
			for _, role := range roles {
				if user.ActiveRole == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.Error(w, r, domain.ErrForbidden("peran aktif tidak berhak mengakses endpoint ini"))
		})
	}
}

// RequireAnyRole memastikan akun memiliki minimal satu peran yang diminta,
// tanpa memedulikan peran aktif saat ini.
func RequireAnyRole(roles ...domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := httpx.AuthUserFrom(r.Context())
			if !ok {
				httpx.Error(w, r, domain.ErrUnauthorized("sesi tidak ditemukan"))
				return
			}
			for _, role := range roles {
				if user.HasRole(role) {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.Error(w, r, domain.ErrForbidden("akun tidak memiliki peran yang dibutuhkan"))
		})
	}
}

// OptionalAuth menyematkan identitas bila token tersedia, tetapi tidak menolak
// permintaan tanpa token.
func OptionalAuth(verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if token := bearerToken(r); token != "" {
				if user, err := verifier.Verify(token); err == nil {
					r = r.WithContext(httpx.WithAuthUser(r.Context(), user))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func bearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		// Klien WebSocket pada sebagian perangkat tidak dapat menyetel header,
		// sehingga token juga diterima melalui query string.
		return strings.TrimSpace(r.URL.Query().Get("access_token"))
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
