// Package domain berisi entitas, nilai, kode kesalahan, dan port (interface)
// yang menjadi bahasa bersama seluruh layer Taxi Talaud.
//
// Layer ini tidak boleh mengimpor package lain di dalam internal/ selain
// standard library, sehingga aturan bisnis tetap dapat diuji tanpa database.
package domain

import (
	"errors"
	"fmt"
	"net/http"
)

// Kode kesalahan yang dipakai pada seluruh response API.
const (
	CodeValidationError        = "VALIDATION_ERROR"
	CodeUnauthorized           = "UNAUTHORIZED"
	CodeForbidden              = "FORBIDDEN"
	CodeNotFound               = "NOT_FOUND"
	CodeConflict               = "CONFLICT"
	CodeOutsideTalaudGeofence  = "OUTSIDE_TALAUD_GEOFENCE"
	CodeInvalidStateTransition = "INVALID_STATE_TRANSITION"
	CodeDriverNotApproved      = "DRIVER_NOT_APPROVED"
	CodeRoleNotAvailable       = "ROLE_NOT_AVAILABLE"
	CodeIdempotencyConflict    = "IDEMPOTENCY_CONFLICT"
	CodeIdempotencyInProgress  = "IDEMPOTENCY_IN_PROGRESS"
	CodeRateLimited            = "RATE_LIMITED"
	CodeInternal               = "INTERNAL_ERROR"
)

// APIError adalah kesalahan terstruktur yang dipetakan langsung ke response HTTP.
type APIError struct {
	Status  int            `json:"-"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewAPIError membuat APIError baru.
func NewAPIError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

// WithDetail melampirkan satu konteks tambahan pada kesalahan.
func (e *APIError) WithDetail(key string, value any) *APIError {
	if e.Details == nil {
		e.Details = map[string]any{}
	}
	e.Details[key] = value
	return e
}

// WithDetails melampirkan beberapa konteks tambahan pada kesalahan.
func (e *APIError) WithDetails(details map[string]any) *APIError {
	for k, v := range details {
		e.WithDetail(k, v)
	}
	return e
}

// IsAPIError melaporkan apakah err adalah *APIError.
func IsAPIError(err error) bool {
	var target *APIError
	return errors.As(err, &target)
}

// AsAPIError memetakan error apa pun menjadi *APIError siap kirim.
// Kesalahan tak dikenal ditutup menjadi 500 agar detail internal tidak bocor.
func AsAPIError(err error) *APIError {
	if err == nil {
		return nil
	}
	var target *APIError
	if errors.As(err, &target) {
		return target
	}
	return NewAPIError(http.StatusInternalServerError, CodeInternal, "terjadi kesalahan internal")
}

// ---- Konstruktor kesalahan yang sering dipakai ----------------------------

// ErrValidation menandai payload yang tidak lolos validasi bentuk.
func ErrValidation(message string) *APIError {
	return NewAPIError(http.StatusBadRequest, CodeValidationError, message)
}

// ErrUnauthorized menandai permintaan tanpa kredensial yang sah.
func ErrUnauthorized(message string) *APIError {
	return NewAPIError(http.StatusUnauthorized, CodeUnauthorized, message)
}

// ErrInvalidCredentials dipakai pada kegagalan login.
func ErrInvalidCredentials() *APIError {
	return NewAPIError(http.StatusUnauthorized, CodeUnauthorized, "email/telepon atau kata sandi salah")
}

// ErrForbidden menandai akses yang tidak diizinkan untuk peran aktif.
func ErrForbidden(message string) *APIError {
	return NewAPIError(http.StatusForbidden, CodeForbidden, message)
}

// ErrNotFound menandai entitas yang tidak ditemukan.
func ErrNotFound(entity string) *APIError {
	return NewAPIError(http.StatusNotFound, CodeNotFound, fmt.Sprintf("%s tidak ditemukan", entity))
}

// ErrConflict menandai bentrok keadaan (mis. email sudah terpakai).
func ErrConflict(code, message string) *APIError {
	if code == "" {
		code = CodeConflict
	}
	return NewAPIError(http.StatusConflict, code, message)
}

// ErrInvalidTransition menandai perpindahan status trip yang tidak sah.
func ErrInvalidTransition(from, to string) *APIError {
	return NewAPIError(
		http.StatusConflict,
		CodeInvalidStateTransition,
		fmt.Sprintf("perubahan status %s -> %s tidak diizinkan", from, to),
	).WithDetails(map[string]any{"from": from, "to": to})
}

// ErrDriverNotApproved menandai driver yang belum terverifikasi admin.
func ErrDriverNotApproved(status string) *APIError {
	return NewAPIError(http.StatusForbidden, CodeDriverNotApproved,
		"akun driver belum diverifikasi admin").WithDetail("driver_status", status)
}

// ErrRoleNotAvailable menandai permintaan switch-role ke peran yang tidak dimiliki akun.
func ErrRoleNotAvailable(role string) *APIError {
	return NewAPIError(http.StatusForbidden, CodeRoleNotAvailable,
		fmt.Sprintf("akun ini tidak memiliki peran %s", role)).WithDetail("role", role)
}

// ErrOutsideTalaud menandai koordinat di luar geofence Kepulauan Talaud.
func ErrOutsideTalaud(points []GeoPoint) *APIError {
	return NewAPIError(http.StatusUnprocessableEntity, CodeOutsideTalaudGeofence,
		"koordinat berada di luar wilayah Kabupaten Kepulauan Talaud").
		WithDetails(map[string]any{
			"outside_points": points,
			"geofence":       GeofenceNameTalaud,
		})
}

// ErrRateLimited menandai permintaan yang melebihi kuota.
func ErrRateLimited() *APIError {
	return NewAPIError(http.StatusTooManyRequests, CodeRateLimited, "terlalu banyak permintaan, coba lagi nanti")
}

// ErrIdempotencyConflict menandai Idempotency-Key yang dipakai ulang
// dengan payload berbeda.
func ErrIdempotencyConflict() *APIError {
	return NewAPIError(http.StatusConflict, CodeIdempotencyConflict,
		"Idempotency-Key sudah dipakai untuk payload yang berbeda")
}

// ErrIdempotencyInProgress menandai permintaan kembar yang masih diproses.
func ErrIdempotencyInProgress() *APIError {
	return NewAPIError(http.StatusConflict, CodeIdempotencyInProgress,
		"permintaan dengan Idempotency-Key ini sedang diproses")
}

// ErrInternal membungkus kesalahan tak terduga.
func ErrInternal(message string) *APIError {
	return NewAPIError(http.StatusInternalServerError, CodeInternal, message)
}
