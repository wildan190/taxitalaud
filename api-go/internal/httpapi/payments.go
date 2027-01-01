package httpapi

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/payment"
)

// webhookBodyLimit membatasi ukuran body notifikasi Midtrans. Notifikasi
// Midtrans berukuran kecil, sehingga batas ini jauh lebih ketat daripada body
// request biasa sebagai pengaman tambahan pada endpoint tanpa autentikasi JWT.
const webhookBodyLimit = 64 << 10 // 64 KiB

// createPaymentIntent membuat transaksi Snap untuk sebuah trip penumpang.
func (s *server) createPaymentIntent(w http.ResponseWriter, r *http.Request) {
	intent, err := s.deps.Payments.CreateIntent(r.Context(), chi.URLParam(r, "tripId"), authUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, paymentIntentResponse{
		Provider:    intent.Provider,
		Token:       intent.Token,
		RedirectURL: intent.RedirectURL,
	})
}

// midtransWebhook menerima notifikasi pembayaran Midtrans. Endpoint ini tidak
// memakai autentikasi JWT, melainkan memverifikasi signature_key notifikasi.
func (s *server) midtransWebhook(w http.ResponseWriter, r *http.Request) {
	var notification payment.Notification
	if err := decodeNotification(r, &notification); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := s.deps.Payments.ProcessNotification(r.Context(), notification); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
}

// decodeNotification membaca body notifikasi secara toleran: Midtrans mengirim
// banyak field tambahan yang tidak kami pakai, sehingga field tak dikenal harus
// diabaikan (berbeda dari httpx.Decode yang menolak field tak dikenal).
func decodeNotification(r *http.Request, dst any) error {
	if r.Body == nil {
		return domain.ErrValidation("body notifikasi wajib diisi")
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, webhookBodyLimit))
	if err := decoder.Decode(dst); err != nil {
		return domain.ErrValidation("body notifikasi tidak valid")
	}
	return nil
}
