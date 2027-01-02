package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/payment"
)

// webhookBodyLimit membatasi ukuran body notifikasi Midtrans. Notifikasi
// Midtrans berukuran kecil, sehingga batas ini jauh lebih ketat daripada body
// request biasa sebagai pengaman tambahan pada endpoint tanpa autentikasi JWT.
const webhookBodyLimit = 64 << 10 // 64 KiB

// createPaymentIntentBody memuat kanal pembayaran yang dipilih penumpang.
type createPaymentIntentBody struct {
	Channel string `json:"channel"`
}

// createPaymentIntent membuat transaksi Midtrans untuk sebuah trip penumpang
// sesuai kanal yang dipilih (QRIS/Mandiri/BRI/Permata/CIMB/BNI/DANA).
func (s *server) createPaymentIntent(w http.ResponseWriter, r *http.Request) {
	var body createPaymentIntentBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	intent, err := s.deps.Payments.CreateIntent(r.Context(), chi.URLParam(r, "tripId"),
		authUser(r).ID, domain.MidtransChannel(strings.ToUpper(strings.TrimSpace(body.Channel))))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, paymentIntentResponse{
		Provider:    intent.Provider,
		Channel:     intent.Channel,
		Token:       intent.Token,
		RedirectURL: intent.RedirectURL,
		Number:      intent.Number,
		BillerCode:  intent.BillerCode,
		QRURL:       intent.QRURL,
		ExpiresAt:   intent.ExpiresAt,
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
