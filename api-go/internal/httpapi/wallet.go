package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// ---------------------------------------------------------------------------
// DTO
// ---------------------------------------------------------------------------

// walletDTO adalah saldo dompet penumpang beserta poin bonusnya.
type walletDTO struct {
	BalanceIDR int64 `json:"balance_idr"`
	// PointsBalance adalah saldo poin bonus (10 poin per kelipatan Rp10.000
	// transaksi). 1 poin bernilai Rp1 saat ditukar memotong harga.
	PointsBalance int64 `json:"points_balance"`
}

// pointEntryDTO adalah satu mutasi poin bonus untuk riwayat.
type pointEntryDTO struct {
	ID        int64     `json:"id"`
	TripID    string    `json:"trip_id,omitempty"`
	Delta     int64     `json:"delta"`
	Reason    string    `json:"reason"`
	Balance   int64     `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}

type pointPageDTO struct {
	Items  []pointEntryDTO `json:"items"`
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

// topUpDTO adalah satu transaksi top-up saldo dompet.
type topUpDTO struct {
	ID                string             `json:"id"`
	UserID            string             `json:"user_id,omitempty"`
	UserName          string             `json:"user_name,omitempty"`
	OrderID           string             `json:"order_id"`
	GrossAmountIDR    int64              `json:"gross_amount_idr"`
	Status            domain.TopUpStatus `json:"status"`
	PaymentType       string             `json:"payment_type,omitempty"`
	PaymentChannel    string             `json:"payment_channel,omitempty"`
	PaymentNumber     string             `json:"payment_number,omitempty"`
	PaymentBillerCode string             `json:"payment_biller_code,omitempty"`
	PaymentQRURL      string             `json:"payment_qr_url,omitempty"`
	PaymentExpiresAt  *time.Time         `json:"payment_expires_at,omitempty"`
	PaidAt            *time.Time         `json:"paid_at"`
	CreatedAt         time.Time          `json:"created_at"`
}

type topUpPageDTO struct {
	Items  []topUpDTO `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

// topUpIntentResponse adalah hasil pembuatan niat top-up Midtrans. `channel`
// adalah kanal yang dipilih; `number`/`biller_code`/`qr_url` merinci instruksi
// Core API (kosong bila kanal memakai Snap/DANA), sedangkan `redirect_url` hanya
// terisi untuk kanal Snap (DANA).
type topUpIntentResponse struct {
	Provider    string                 `json:"provider"`
	Channel     domain.MidtransChannel `json:"channel"`
	Token       string                 `json:"token"`
	RedirectURL string                 `json:"redirect_url"`
	Number      string                 `json:"number"`
	BillerCode  string                 `json:"biller_code"`
	QRURL       string                 `json:"qr_url"`
	ExpiresAt   *time.Time             `json:"expires_at"`
	TopUpID     string                 `json:"topup_id"`
}

func toTopUpDTO(t domain.TopUp) topUpDTO {
	return topUpDTO{
		ID:                t.ID,
		UserID:            t.UserID,
		UserName:          t.UserName,
		OrderID:           t.OrderID,
		GrossAmountIDR:    t.GrossAmountIDR,
		Status:            t.Status,
		PaymentType:       t.PaymentType,
		PaymentChannel:    t.PaymentChannel,
		PaymentNumber:     t.PaymentNumber,
		PaymentBillerCode: t.PaymentBillerCode,
		PaymentQRURL:      t.PaymentQRURL,
		PaymentExpiresAt:  t.PaymentExpiresAt,
		PaidAt:            t.PaidAt,
		CreatedAt:         t.CreatedAt,
	}
}

func toTopUpDTOs(items []domain.TopUp) []topUpDTO {
	out := make([]topUpDTO, 0, len(items))
	for _, item := range items {
		out = append(out, toTopUpDTO(item))
	}
	return out
}

// ---------------------------------------------------------------------------
// Handler penumpang
// ---------------------------------------------------------------------------

// walletSummary mengembalikan saldo dompet dan poin bonus penumpang yang memanggil.
func (s *server) walletSummary(w http.ResponseWriter, r *http.Request) {
	userID := authUser(r).ID
	wallet, err := s.deps.Payments.WalletSummary(r.Context(), userID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	dto := walletDTO{BalanceIDR: wallet.BalanceIDR}
	// Saldo poin bersifat pelengkap: kegagalan membacanya tidak menggagalkan
	// pengambilan saldo dompet.
	if points, err := s.deps.Points.Get(r.Context(), userID); err == nil && points != nil {
		dto.PointsBalance = points.Balance
	}
	httpx.JSON(w, r, http.StatusOK, dto)
}

// pointsSummary mengembalikan saldo poin bonus penumpang yang memanggil.
func (s *server) pointsSummary(w http.ResponseWriter, r *http.Request) {
	points, err := s.deps.Points.Get(r.Context(), authUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]int64{"balance": points.Balance})
}

// listPointsHistory mengembalikan riwayat mutasi poin milik penumpang.
func (s *server) listPointsHistory(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 100)
	offset := queryInt(r, "offset", 0, 0)

	entries, total, err := s.deps.Points.History(r.Context(), authUser(r).ID, limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]pointEntryDTO, 0, len(entries))
	for _, entry := range entries {
		items = append(items, pointEntryDTO{
			ID:        entry.ID,
			TripID:    entry.TripID,
			Delta:     entry.Delta,
			Reason:    entry.Reason,
			Balance:   entry.Balance,
			CreatedAt: entry.CreatedAt,
		})
	}
	httpx.JSON(w, r, http.StatusOK, pointPageDTO{
		Items: items, Total: total, Limit: limit, Offset: offset,
	})
}

type createTopUpBody struct {
	AmountIDR int64  `json:"amount_idr"`
	Channel   string `json:"channel"`
}

// createTopUpIntent membuat transaksi Midtrans untuk menambah saldo dompet
// sesuai kanal yang dipilih (QRIS/Mandiri/BRI/Permata/CIMB/BNI/DANA).
func (s *server) createTopUpIntent(w http.ResponseWriter, r *http.Request) {
	var body createTopUpBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	intent, err := s.deps.Payments.CreateTopUpIntent(r.Context(), authUser(r).ID, body.AmountIDR,
		domain.MidtransChannel(strings.ToUpper(strings.TrimSpace(body.Channel))))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, topUpIntentResponse{
		Provider:    intent.Provider,
		Channel:     intent.Channel,
		Token:       intent.Token,
		RedirectURL: intent.RedirectURL,
		Number:      intent.Number,
		BillerCode:  intent.BillerCode,
		QRURL:       intent.QRURL,
		ExpiresAt:   intent.ExpiresAt,
		TopUpID:     intent.TopUpID,
	})
}

// listWalletTopUps mengembalikan riwayat top-up milik penumpang yang memanggil.
func (s *server) listWalletTopUps(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 100)
	offset := queryInt(r, "offset", 0, 0)

	items, total, err := s.deps.Payments.TopUpHistory(r.Context(), authUser(r).ID, limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, topUpPageDTO{
		Items: toTopUpDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}

// getTopUp mengembalikan detail satu transaksi top-up milik penumpang.
func (s *server) getTopUp(w http.ResponseWriter, r *http.Request) {
	topup, err := s.deps.Payments.TopUpStatus(r.Context(), authUser(r).ID, chi.URLParam(r, "topUpId"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toTopUpDTO(*topup))
}

// ---------------------------------------------------------------------------
// Handler admin
// ---------------------------------------------------------------------------

// adminTopUps mengembalikan seluruh riwayat top-up untuk panel admin.
func (s *server) adminTopUps(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 200)
	offset := queryInt(r, "offset", 0, 0)

	items, total, err := s.deps.Payments.AdminTopUpList(r.Context(), limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, topUpPageDTO{
		Items: toTopUpDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}
