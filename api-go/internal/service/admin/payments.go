package admin

import (
	"context"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// PaymentSettings mengambil konfigurasi pembayaran yang berlaku.
func (s *Service) PaymentSettings(ctx context.Context) (*domain.PaymentSettings, error) {
	return s.payments.Get(ctx)
}

// UpdatePaymentSettings menyimpan konfigurasi pembayaran baru. Kredensial
// Midtrans sengaja tidak ditulis ke catatan audit.
func (s *Service) UpdatePaymentSettings(ctx context.Context, actor Actor, settings *domain.PaymentSettings) (*domain.PaymentSettings, error) {
	settings.MidtransServerKey = strings.TrimSpace(settings.MidtransServerKey)
	settings.MidtransClientKey = strings.TrimSpace(settings.MidtransClientKey)
	settings.MidtransMerchantID = strings.TrimSpace(settings.MidtransMerchantID)
	if err := settings.Validate(); err != nil {
		return nil, err
	}
	settings.UpdatedBy = actor.ID
	if err := s.payments.Save(ctx, settings); err != nil {
		return nil, err
	}
	updated, err := s.payments.Get(ctx)
	if err != nil {
		return nil, err
	}
	s.record(ctx, actor, "payment.update", "payment", "settings", nil, map[string]any{
		"cash_active":     updated.CashActive,
		"midtrans_active": updated.MidtransActive,
		"wallet_active":   updated.WalletActive,
		"midtrans_mode":   string(updated.MidtransMode),
	})
	return updated, nil
}
