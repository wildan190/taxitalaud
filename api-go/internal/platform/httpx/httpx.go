// Package httpx berisi utilitas HTTP bersama: penulisan JSON, pemetaan error,
// dan konteks request id.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// MaxBodyBytes membatasi ukuran body request agar tidak memakan memori.
const MaxBodyBytes = 1 << 20 // 1 MiB

type contextKey string

const (
	requestIDKey contextKey = "request_id"
	authUserKey  contextKey = "auth_user"
)

// WithRequestID menyimpan request id pada konteks.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestID mengambil request id dari konteks.
func RequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// WithAuthUser menyimpan identitas pemanggil pada konteks.
func WithAuthUser(ctx context.Context, user domain.AuthUser) context.Context {
	return context.WithValue(ctx, authUserKey, user)
}

// AuthUserFrom mengambil identitas pemanggil dari konteks.
func AuthUserFrom(ctx context.Context) (domain.AuthUser, bool) {
	user, ok := ctx.Value(authUserKey).(domain.AuthUser)
	return user, ok
}

// ErrorResponse adalah bentuk standar seluruh response kesalahan.
type ErrorResponse struct {
	Code      string         `json:"code"`
	Message   string         `json:"message"`
	Details   map[string]any `json:"details,omitempty"`
	RequestID string         `json:"request_id,omitempty"`
}

// JSON menulis payload sebagai JSON dengan status tertentu.
func JSON(w http.ResponseWriter, r *http.Request, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.ErrorContext(r.Context(), "gagal menulis response json", "error", err)
	}
}

// NoContent menulis response tanpa body.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// Error memetakan error menjadi response JSON dengan status yang tepat.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	apiErr := domain.AsAPIError(err)
	if apiErr.Status >= http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "kesalahan internal",
			"error", err,
			"path", r.URL.Path,
			"request_id", RequestID(r.Context()),
		)
	}
	JSON(w, r, apiErr.Status, ErrorResponse{
		Code:      apiErr.Code,
		Message:   apiErr.Message,
		Details:   apiErr.Details,
		RequestID: RequestID(r.Context()),
	})
}

// Decode membaca body JSON secara ketat dan menolak field yang tidak dikenal
// maupun body yang terlalu besar.
func Decode(r *http.Request, dst any) error {
	if r.Body == nil {
		return domain.ErrValidation("body request wajib diisi")
	}
	limited := io.LimitReader(r.Body, MaxBodyBytes+1)
	decoder := json.NewDecoder(limited)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		switch {
		case errors.Is(err, io.EOF):
			return domain.ErrValidation("body request kosong")
		case errors.As(err, &syntaxErr):
			return domain.ErrValidation("format JSON tidak valid")
		case errors.As(err, &typeErr):
			return domain.ErrValidation(fmt.Sprintf("field %q bertipe salah", typeErr.Field))
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			field := strings.TrimPrefix(err.Error(), "json: unknown field ")
			return domain.ErrValidation(fmt.Sprintf("field %s tidak dikenal", field))
		default:
			return domain.ErrValidation("body request tidak dapat dibaca")
		}
	}
	// Pastikan tidak ada payload tambahan setelah satu objek JSON.
	if decoder.More() {
		return domain.ErrValidation("body request memuat lebih dari satu objek JSON")
	}
	return nil
}

// Page adalah bentuk umum response berhalaman.
type Page[T any] struct {
	Items  []T `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// NewPage menyusun response berhalaman.
func NewPage[T any](items []T, total, limit, offset int) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Total: total, Limit: limit, Offset: offset}
}
