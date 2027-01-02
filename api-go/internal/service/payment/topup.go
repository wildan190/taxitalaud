package payment

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// topUpOrderPrefix menandai order_id Midtrans milik transaksi top-up saldo
// dompet, agar notifikasi webhook dapat dibedakan dari order perjalanan.
const topUpOrderPrefix = "TOPUP-"

// topUpOrderIDFor menyusun order_id deterministik untuk sebuah top-up.
// Bentuk: TOPUP-<id pendek>-<unix timestamp>.
func topUpOrderIDFor(seed string, at time.Time) string {
	short := strings.ReplaceAll(seed, "-", "")
	if len(short) > 8 {
		short = short[:8]
	}
	return fmt.Sprintf("%s%s-%d", topUpOrderPrefix, short, at.Unix())
}

// CreateTopUpIntent membuat transaksi Midtrans untuk menambah saldo dompet
// penumpang sesuai kanal yang dipilih. Nominal dibatasi agar wajar dan Midtrans
// harus aktif.
func (s *Service) CreateTopUpIntent(ctx context.Context, userID string, amountIDR int64, channel domain.MidtransChannel) (Intent, error) {
	if amountIDR < domain.MinTopUpIDR || amountIDR > domain.MaxTopUpIDR {
		return Intent{}, domain.ErrValidation(fmt.Sprintf(
			"nominal top-up harus antara Rp%d dan Rp%d", domain.MinTopUpIDR, domain.MaxTopUpIDR))
	}
	if !channel.Valid() {
		return Intent{}, domain.ErrValidation("pilih kanal pembayaran terlebih dahulu")
	}
	settings, err := s.payments.Get(ctx)
	if err != nil {
		return Intent{}, err
	}
	if !settings.MidtransActive {
		return Intent{}, domain.ErrConflict(domain.CodeConflict, "pembayaran Midtrans sedang tidak aktif")
	}
	serverKey, mode, err := s.resolveCredentials(ctx)
	if err != nil {
		return Intent{}, err
	}

	customerName, customerPhone := "", ""
	if user, err := s.users.ByID(ctx, userID); err == nil {
		customerName, customerPhone = user.FullName, user.Phone
	}

	orderID := topUpOrderIDFor(uuid.NewString(), s.clock.Now())
	outcome, err := s.chargeMidtrans(ctx, mode, serverKey, orderID, amountIDR, channel, customerName, customerPhone)
	if err != nil {
		s.log.ErrorContext(ctx, "gagal membuat transaksi Midtrans top-up", "error", err, "user_id", userID)
		return Intent{}, domain.NewAPIError(http.StatusBadGateway, domain.CodeInternal,
			"gagal membuat transaksi pembayaran Midtrans")
	}

	topup := &domain.TopUp{
		ID:                uuid.NewString(),
		UserID:            userID,
		OrderID:           orderID,
		GrossAmountIDR:    amountIDR,
		Status:            domain.TopUpStatusPending,
		PaymentToken:      outcome.Token,
		PaymentChannel:    string(channel),
		PaymentNumber:     outcome.Number,
		PaymentBillerCode: outcome.BillerCode,
		PaymentQRURL:      outcome.QRURL,
		PaymentExpiresAt:  outcome.ExpiresAt,
	}
	if err := s.topups.Create(ctx, topup); err != nil {
		return Intent{}, err
	}
	return Intent{
		Provider:    string(domain.PaymentMethodMidtrans),
		Channel:     channel,
		Token:       outcome.Token,
		RedirectURL: outcome.RedirectURL,
		Number:      outcome.Number,
		BillerCode:  outcome.BillerCode,
		QRURL:       outcome.QRURL,
		ExpiresAt:   outcome.ExpiresAt,
		TopUpID:     topup.ID,
	}, nil
}

// processTopUpNotification menerapkan notifikasi webhook Midtrans pada sebuah
// transaksi top-up. Pengkreditan saldo dilakukan tepat sekali di repositori.
func (s *Service) processTopUpNotification(ctx context.Context, n Notification, status domain.PaymentStatus) error {
	topup, err := s.topups.ByOrderID(ctx, n.OrderID)
	if err != nil {
		return err
	}
	if topup.Status.IsFinal() {
		return nil
	}
	switch status {
	case domain.PaymentStatusPaid:
		return s.topups.Settle(ctx, topup.ID, domain.TopUpStatusPaid, n.PaymentType, s.clock.Now())
	case domain.PaymentStatusFailed:
		return s.topups.Settle(ctx, topup.ID, domain.TopUpStatusFailed, n.PaymentType, time.Time{})
	default:
		// Masih menunggu penyelesaian; tidak ada perubahan.
		return nil
	}
}

// WalletSummary mengembalikan saldo dompet seorang penumpang.
func (s *Service) WalletSummary(ctx context.Context, userID string) (*domain.Wallet, error) {
	return s.wallets.Get(ctx, userID)
}

// TopUpHistory mengambil riwayat top-up milik seorang penumpang.
func (s *Service) TopUpHistory(ctx context.Context, userID string, limit, offset int) ([]domain.TopUp, int, error) {
	return s.topups.List(ctx, domain.TopUpFilter{UserID: userID, Limit: limit, Offset: offset})
}

// TopUpStatus mengambil satu transaksi top-up milik seorang penumpang.
func (s *Service) TopUpStatus(ctx context.Context, userID, topUpID string) (*domain.TopUp, error) {
	topup, err := s.topups.ByID(ctx, topUpID)
	if err != nil {
		return nil, err
	}
	if topup.UserID != userID {
		return nil, domain.ErrForbidden("tidak berhak melihat top-up ini")
	}
	return topup, nil
}

// AdminTopUpList mengambil seluruh riwayat top-up untuk panel admin.
func (s *Service) AdminTopUpList(ctx context.Context, limit, offset int) ([]domain.TopUp, int, error) {
	return s.topups.List(ctx, domain.TopUpFilter{Limit: limit, Offset: offset})
}
