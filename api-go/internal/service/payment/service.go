package payment

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Notification adalah payload notifikasi pembayaran dari Midtrans. Hanya field
// yang dipakai yang dipetakan; field lain pada body diabaikan.
type Notification struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
}

// Intent adalah hasil pembuatan niat pembayaran Snap.
type Intent struct {
	Provider    string
	Token       string
	RedirectURL string
	// TopUpID diisi khusus untuk niat top-up saldo dompet; kosong untuk trip.
	TopUpID string
}

// Options memuat konfigurasi layanan pembayaran.
type Options struct {
	// ServerKey, ClientKey, dan IsProduction adalah kredensial Midtrans dari
	// environment. Nilainya dipakai sebagai cadangan bila kredensial yang
	// disimpan admin di database kosong.
	ServerKey    string
	ClientKey    string
	IsProduction bool
	// Snap membangun klien Snap. Bila nil, dipakai klien HTTP bawaan.
	Snap   SnapClientFactory
	Logger *slog.Logger
	Clock  domain.Clock
}

// Service mengoordinasikan pembuatan transaksi Snap dan pemrosesan webhook.
type Service struct {
	trips    domain.TripRepository
	payments domain.PaymentSettingsRepository
	topups   domain.TopUpRepository
	wallets  domain.WalletRepository
	users    domain.UserRepository
	snap     SnapClientFactory
	clock    domain.Clock
	log      *slog.Logger
	opts     Options
}

// New membuat layanan pembayaran baru.
func New(
	trips domain.TripRepository,
	payments domain.PaymentSettingsRepository,
	topups domain.TopUpRepository,
	wallets domain.WalletRepository,
	users domain.UserRepository,
	opts Options,
) *Service {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.Snap == nil {
		opts.Snap = NewSnapClientFactory(opts.Logger)
	}
	if opts.Clock == nil {
		opts.Clock = domain.SystemClock{}
	}
	return &Service{
		trips: trips, payments: payments, topups: topups, wallets: wallets, users: users,
		snap: opts.Snap, clock: opts.Clock, log: opts.Logger, opts: opts,
	}
}

// CreateIntent membuat transaksi Snap untuk sebuah trip milik penumpang.
// Urutan pemeriksaan menjamin pemanggil yang bukan penumpang pemilik trip,
// trip tanpa metode Midtrans, atau tanpa kredensial menerima galat 4xx yang
// jelas — bukan 500.
func (s *Service) CreateIntent(ctx context.Context, tripID, passengerID string) (Intent, error) {
	trip, err := s.trips.ByID(ctx, tripID)
	if err != nil {
		return Intent{}, err
	}
	if trip.PassengerID != passengerID {
		return Intent{}, domain.ErrForbidden("hanya penumpang pemilik perjalanan yang dapat memulai pembayaran")
	}
	if trip.PaymentMethod != domain.PaymentMethodMidtrans {
		return Intent{}, domain.ErrConflict(domain.CodeConflict,
			"perjalanan ini tidak memakai metode pembayaran Midtrans")
	}
	if trip.PaymentStatus == domain.PaymentStatusPaid {
		return Intent{}, domain.ErrConflict(domain.CodeConflict,
			"pembayaran perjalanan ini sudah lunas")
	}
	serverKey, mode, err := s.resolveCredentials(ctx)
	if err != nil {
		return Intent{}, err
	}

	orderID := orderIDFor(trip.ID, s.clock.Now())
	result, err := s.snap(mode, serverKey).CreateTransaction(ctx, TransactionParams{
		OrderID:      orderID,
		GrossAmount:  trip.FareIDR,
		CustomerName: trip.PassengerName,
	})
	if err != nil {
		// Sertakan detail bagi log internal, tetapi balasan ke klien hanya
		// pesan umum agar detail upstream tidak bocor.
		s.log.ErrorContext(ctx, "gagal membuat transaksi Snap", "error", err, "trip_id", trip.ID)
		return Intent{}, domain.NewAPIError(http.StatusBadGateway, domain.CodeInternal,
			"gagal membuat transaksi pembayaran Midtrans")
	}
	if err := s.trips.SavePaymentIntent(ctx, trip.ID, orderID, result.Token); err != nil {
		return Intent{}, err
	}
	return Intent{
		Provider:    string(domain.PaymentMethodMidtrans),
		Token:       result.Token,
		RedirectURL: result.RedirectURL,
	}, nil
}

// ProcessNotification memverifikasi dan menerapkan notifikasi webhook Midtrans.
// Metode ini idempoten: notifikasi berulang atau yang datang setelah status
// pembayaran mencapai keadaan akhir (PAID/FAILED) tidak mengubah hasil akhir.
func (s *Service) ProcessNotification(ctx context.Context, n Notification) error {
	if strings.TrimSpace(n.OrderID) == "" || strings.TrimSpace(n.SignatureKey) == "" {
		return domain.ErrValidation("notifikasi Midtrans tidak lengkap")
	}
	serverKey, _, err := s.resolveCredentials(ctx)
	if err != nil {
		// Tanpa kredensial, signature tidak dapat diverifikasi.
		return domain.ErrUnauthorized("kredensial Midtrans belum dikonfigurasi")
	}
	if !VerifySignature(n.OrderID, n.StatusCode, n.GrossAmount, serverKey, n.SignatureKey) {
		return domain.ErrUnauthorized("signature notifikasi Midtrans tidak valid")
	}

	status, ok := MapTransactionStatus(n.TransactionStatus, n.FraudStatus)
	if !ok {
		// Status tak dikenal diabaikan agar webhook tidak dianggap gagal.
		return nil
	}

	// Order top-up saldo dompet memakai awalan khusus; sisanya adalah trip.
	if strings.HasPrefix(n.OrderID, topUpOrderPrefix) {
		return s.processTopUpNotification(ctx, n, status)
	}

	trip, err := s.trips.ByPaymentOrderID(ctx, n.OrderID)
	if err != nil {
		return err
	}
	if trip.PaymentStatus == status || trip.PaymentStatus.IsFinal() {
		// Tidak ada perubahan, atau status sudah final dan tidak boleh diubah.
		return nil
	}
	return s.trips.SetPaymentStatus(ctx, trip.ID, status)
}

// resolveCredentials menentukan server key dan mode Midtrans yang berlaku.
//
// Sumber kebenaran: kredensial yang diisi admin pada database (tabel
// payment_settings) diprioritaskan bila terisi, karena admin dapat menggantinya
// dari panel tanpa perlu deploy ulang. Bila kolomnya kosong — mis. deploy baru
// yang hanya menyetel environment — barulah dipakai nilai dari environment.
func (s *Service) resolveCredentials(ctx context.Context) (string, domain.MidtransMode, error) {
	if settings, err := s.payments.Get(ctx); err == nil {
		if key := strings.TrimSpace(settings.MidtransServerKey); key != "" {
			mode := settings.MidtransMode
			if !mode.Valid() {
				mode = domain.MidtransModeSandbox
			}
			return key, mode, nil
		}
	}
	if key := strings.TrimSpace(s.opts.ServerKey); key != "" {
		mode := domain.MidtransModeSandbox
		if s.opts.IsProduction {
			mode = domain.MidtransModeProduction
		}
		return key, mode, nil
	}
	return "", "", domain.ErrConflict(domain.CodeConflict, "kredensial Midtrans belum dikonfigurasi")
}

// MapTransactionStatus memetakan status transaksi Midtrans ke status pembayaran
// internal. Nilai kedua bernilai false bila status tidak dikenal.
func MapTransactionStatus(transactionStatus, fraudStatus string) (domain.PaymentStatus, bool) {
	switch strings.ToLower(strings.TrimSpace(transactionStatus)) {
	case "capture":
		// Capture dengan fraud challenge masih menunggu peninjauan Midtrans.
		if strings.EqualFold(strings.TrimSpace(fraudStatus), "challenge") {
			return domain.PaymentStatusPending, true
		}
		return domain.PaymentStatusPaid, true
	case "settlement":
		return domain.PaymentStatusPaid, true
	case "pending":
		return domain.PaymentStatusPending, true
	case "deny", "cancel", "expire", "failure":
		return domain.PaymentStatusFailed, true
	default:
		return "", false
	}
}

// orderIDFor menyusun order_id deterministik dari trip agar notifikasi webhook
// dapat dicocokkan. Bentuk: TRIP-<id pendek>-<unix timestamp>.
func orderIDFor(tripID string, at time.Time) string {
	short := strings.ReplaceAll(tripID, "-", "")
	if len(short) > 8 {
		short = short[:8]
	}
	return fmt.Sprintf("TRIP-%s-%d", short, at.Unix())
}
