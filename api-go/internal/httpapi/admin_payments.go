package httpapi

import (
	"net/http"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// adminPaymentSettings mengembalikan konfigurasi pembayaran yang berlaku.
func (s *server) adminPaymentSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := s.deps.Admin.PaymentSettings(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPaymentSettingsDTO(settings))
}

type adminPaymentSettingsBody struct {
	CashActive         *bool  `json:"cash_active"`
	MidtransActive     *bool  `json:"midtrans_active"`
	WalletActive       *bool  `json:"wallet_active"`
	MidtransServerKey  string `json:"midtrans_server_key"`
	MidtransClientKey  string `json:"midtrans_client_key"`
	MidtransMerchantID string `json:"midtrans_merchant_id"`
	MidtransMode       string `json:"midtrans_mode"`
}

// adminUpdatePaymentSettings menyimpan konfigurasi pembayaran (tunai, Midtrans, dompet).
func (s *server) adminUpdatePaymentSettings(w http.ResponseWriter, r *http.Request) {
	var body adminPaymentSettingsBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}

	mode := domain.MidtransMode(strings.ToUpper(strings.TrimSpace(body.MidtransMode)))
	if mode == "" {
		mode = domain.MidtransModeSandbox
	}
	if !mode.Valid() {
		httpx.Error(w, r, domain.ErrValidation("mode Midtrans harus SANDBOX atau PRODUCTION"))
		return
	}
	cash := true
	if body.CashActive != nil {
		cash = *body.CashActive
	}
	midtrans := false
	if body.MidtransActive != nil {
		midtrans = *body.MidtransActive
	}
	wallet := false
	if body.WalletActive != nil {
		wallet = *body.WalletActive
	}

	updated, err := s.deps.Admin.UpdatePaymentSettings(r.Context(), adminActor(r), &domain.PaymentSettings{
		CashActive:         cash,
		MidtransActive:     midtrans,
		WalletActive:       wallet,
		MidtransServerKey:  body.MidtransServerKey,
		MidtransClientKey:  body.MidtransClientKey,
		MidtransMerchantID: body.MidtransMerchantID,
		MidtransMode:       mode,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPaymentSettingsDTO(updated))
}
