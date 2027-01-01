package middleware

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// maxReplayBody adalah ukuran maksimum response yang disimpan untuk diputar ulang.
const maxReplayBody = 256 << 10 // 256 KiB

// Idempotency memastikan permintaan tulis dengan Idempotency-Key yang sama
// hanya dieksekusi sekali, lalu memutar ulang response pertama.
//
// Perilaku:
//   - Tanpa header Idempotency-Key -> dilewatkan apa adanya.
//   - Kunci sudah selesai dengan payload sama -> response pertama dikembalikan ulang.
//   - Kunci sudah selesai dengan payload berbeda -> 409 IDEMPOTENCY_CONFLICT.
//   - Kunci sedang diproses -> 409 IDEMPOTENCY_IN_PROGRESS.
//
// Middleware ini tidak dipasang pada rute WebSocket/SSE karena response-nya streaming.
func Idempotency(store domain.IdempotencyStore, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
			if key == "" || !isWriteMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}
			if len(key) > 200 {
				httpx.Error(w, r, domain.ErrValidation("Idempotency-Key maksimal 200 karakter"))
				return
			}

			body, err := io.ReadAll(io.LimitReader(r.Body, httpx.MaxBodyBytes+1))
			if err != nil {
				httpx.Error(w, r, domain.ErrValidation("body request tidak dapat dibaca"))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))

			userID := ""
			if user, ok := httpx.AuthUserFrom(r.Context()); ok {
				userID = user.ID
			}

			hash := requestHash(r.Method, r.URL.Path, body)

			if replayed := replayIfStored(w, r, store, key, hash, userID); replayed {
				return
			}

			record := &domain.IdempotencyRecord{
				Key:         key,
				Endpoint:    r.Method + " " + r.URL.Path,
				UserID:      userID,
				RequestHash: hash,
			}
			claimed, err := store.Claim(r.Context(), record)
			if err != nil {
				log.ErrorContext(r.Context(), "gagal mengklaim idempotency key", "error", err, "key", key)
				next.ServeHTTP(w, r)
				return
			}
			if !claimed {
				// Permintaan kembar menang balapan klaim.
				if replayIfStored(w, r, store, key, hash, userID) {
					return
				}
				httpx.Error(w, r, domain.ErrIdempotencyInProgress())
				return
			}

			buffer := &bufferedWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(buffer, r)

			payload := buffer.body.Bytes()
			if len(payload) > maxReplayBody {
				log.WarnContext(r.Context(), "response terlalu besar untuk idempotency replay",
					"key", key, "bytes", len(payload))
				payload = nil
			}
			record.StatusCode = buffer.status
			record.ResponseBody = payload
			if err := store.Save(r.Context(), record); err != nil {
				log.ErrorContext(r.Context(), "gagal menyimpan hasil idempotent", "error", err, "key", key)
			}

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(buffer.status)
			if len(payload) > 0 {
				_, _ = w.Write(payload)
			}
		})
	}
}

// replayIfStored mengembalikan true bila response sudah ditulis dari catatan lama.
func replayIfStored(
	w http.ResponseWriter,
	r *http.Request,
	store domain.IdempotencyStore,
	key, hash, userID string,
) bool {
	record, err := store.Get(r.Context(), key)
	if err != nil || record == nil {
		return false
	}
	if record.UserID != userID {
		httpx.Error(w, r, domain.ErrForbidden("Idempotency-Key sudah dipakai akun lain"))
		return true
	}
	if record.RequestHash != hash {
		httpx.Error(w, r, domain.ErrIdempotencyConflict())
		return true
	}
	if record.StatusCode == 0 {
		httpx.Error(w, r, domain.ErrIdempotencyInProgress())
		return true
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Idempotent-Replay", "true")
	w.WriteHeader(record.StatusCode)
	if len(record.ResponseBody) > 0 {
		_, _ = w.Write(record.ResponseBody)
	}
	return true
}

func requestHash(method, path string, body []byte) string {
	sum := sha256.New()
	sum.Write([]byte(method))
	sum.Write([]byte{' '})
	sum.Write([]byte(path))
	sum.Write([]byte{'\n'})
	sum.Write(body)
	return hex.EncodeToString(sum.Sum(nil))
}

func isWriteMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return true
	default:
		return false
	}
}

// bufferedWriter menahan response agar dapat disimpan setelah selesai.
type bufferedWriter struct {
	http.ResponseWriter
	status      int
	body        bytes.Buffer
	wroteHeader bool
}

func (b *bufferedWriter) WriteHeader(code int) {
	if b.wroteHeader {
		return
	}
	b.status = code
	b.wroteHeader = true
}

func (b *bufferedWriter) Write(p []byte) (int, error) {
	if !b.wroteHeader {
		b.WriteHeader(http.StatusOK)
	}
	return b.body.Write(p)
}

func (b *bufferedWriter) Flush() {}

// Unwrap memungkinkan akses ke writer asli.
func (b *bufferedWriter) Unwrap() http.ResponseWriter { return b.ResponseWriter }

// Hijack ditolak karena rute streaming tidak memakai middleware ini.
func (b *bufferedWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, fmt.Errorf("hijack tidak didukung pada middleware idempotency")
}
