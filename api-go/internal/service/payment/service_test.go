package payment

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// fakeTripRepo adalah implementasi domain.TripRepository untuk pengujian.
// Metode yang tidak dipakai dibiarkan lewat embed antarmuka (akan panik bila
// terpanggil, sehingga penyalahgunaan cepat terlihat).
type fakeTripRepo struct {
	domain.TripRepository
	trip            *domain.Trip
	savedOrderID    string
	savedToken      string
	savedCharge     domain.PaymentCharge
	statusSet       domain.PaymentStatus
	statusSetCalled bool
}

func (f *fakeTripRepo) ByID(context.Context, string) (*domain.Trip, error) {
	return f.trip, nil
}

func (f *fakeTripRepo) SavePaymentIntent(_ context.Context, _, orderID, token string, charge domain.PaymentCharge) error {
	f.savedOrderID, f.savedToken, f.savedCharge = orderID, token, charge
	return nil
}

func (f *fakeTripRepo) ByPaymentOrderID(context.Context, string) (*domain.Trip, error) {
	return f.trip, nil
}

func (f *fakeTripRepo) SetPaymentStatus(_ context.Context, _ string, status domain.PaymentStatus) error {
	f.statusSet, f.statusSetCalled = status, true
	return nil
}

// fakePaymentSettings adalah implementasi domain.PaymentSettingsRepository
// untuk pengujian.
type fakePaymentSettings struct {
	domain.PaymentSettingsRepository
	settings *domain.PaymentSettings
}

func (f *fakePaymentSettings) Get(context.Context) (*domain.PaymentSettings, error) {
	return f.settings, nil
}

// Fakes minimal untuk repositori baru yang tidak dipakai pada pengujian ini.
// Metode yang terpanggil akan panik lewat embed antarmuka nil.
type fakeTopUpRepo struct{ domain.TopUpRepository }
type fakeWalletRepo struct{ domain.WalletRepository }
type fakeUserRepo struct{ domain.UserRepository }

// newTestService merangkai layanan pembayaran dengan repositori dompet/top-up
// tiruan agar pengujian jalur trip tetap ringkas.
func newTestService(trips domain.TripRepository, settings domain.PaymentSettingsRepository, opts Options) *Service {
	return New(trips, settings, &fakeTopUpRepo{}, &fakeWalletRepo{}, &fakeUserRepo{}, opts)
}

func TestServiceCreateIntentSukses(t *testing.T) {
	const serverKey = "SB-Mid-server-uji"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"token":"snap-token-123","redirect_url":"https://app.sandbox.midtrans.com/snap/v3/redirection/snap-token-123"}`)
	}))
	defer server.Close()

	factory := func(_ domain.MidtransMode, key string) SnapClient {
		return newTestSnap(server.URL, key, server.Client())
	}
	trips := &fakeTripRepo{trip: &domain.Trip{
		ID:            "6f1e6f1e-0000-0000-0000-000000000000",
		PassengerID:   "penumpang-1",
		PassengerName: "Budi",
		PaymentMethod: domain.PaymentMethodMidtrans,
		PaymentStatus: domain.PaymentStatusNone,
		FareIDR:       25000,
	}}
	settings := &fakePaymentSettings{settings: &domain.PaymentSettings{}}
	service := newTestService(trips, settings, Options{ServerKey: serverKey, Snap: factory, Logger: loggerBisu()})

	intent, err := service.CreateIntent(context.Background(), trips.trip.ID, "penumpang-1", domain.MidtransChannelDANA)
	if err != nil {
		t.Fatalf("CreateIntent mengembalikan galat: %v", err)
	}
	if intent.Provider != string(domain.PaymentMethodMidtrans) {
		t.Fatalf("provider = %q, ingin %q", intent.Provider, domain.PaymentMethodMidtrans)
	}
	if intent.Token != "snap-token-123" {
		t.Fatalf("token = %q, ingin %q", intent.Token, "snap-token-123")
	}
	if intent.RedirectURL == "" {
		t.Fatal("redirect_url kosong, ingin terisi")
	}
	if !strings.HasPrefix(trips.savedOrderID, "TRIP-") {
		t.Fatalf("order_id = %q, ingin berawalan TRIP-", trips.savedOrderID)
	}
	if trips.savedToken != "snap-token-123" {
		t.Fatalf("token tersimpan = %q, ingin %q", trips.savedToken, "snap-token-123")
	}
}

func TestServiceCreateIntentBukanPemilik(t *testing.T) {
	trips := &fakeTripRepo{trip: &domain.Trip{
		ID:            "trip-1",
		PassengerID:   "penumpang-1",
		PaymentMethod: domain.PaymentMethodMidtrans,
	}}
	service := newTestService(trips, &fakePaymentSettings{settings: &domain.PaymentSettings{}},
		Options{ServerKey: "SB-Mid-server-uji", Logger: loggerBisu()})

	_, err := service.CreateIntent(context.Background(), "trip-1", "penumpang-lain", domain.MidtransChannelQRIS)
	if domain.AsAPIError(err).Status != http.StatusForbidden {
		t.Fatalf("status = %d, ingin 403", domain.AsAPIError(err).Status)
	}
}

func TestServiceCreateIntentMetodeBukanMidtrans(t *testing.T) {
	trips := &fakeTripRepo{trip: &domain.Trip{
		ID:            "trip-1",
		PassengerID:   "penumpang-1",
		PaymentMethod: domain.PaymentMethodCash,
	}}
	service := newTestService(trips, &fakePaymentSettings{settings: &domain.PaymentSettings{}},
		Options{ServerKey: "SB-Mid-server-uji", Logger: loggerBisu()})

	_, err := service.CreateIntent(context.Background(), "trip-1", "penumpang-1", domain.MidtransChannelQRIS)
	if domain.AsAPIError(err).Status != http.StatusConflict {
		t.Fatalf("status = %d, ingin 409", domain.AsAPIError(err).Status)
	}
}

func TestServiceCreateIntentTanpaKredensial(t *testing.T) {
	trips := &fakeTripRepo{trip: &domain.Trip{
		ID:            "trip-1",
		PassengerID:   "penumpang-1",
		PaymentMethod: domain.PaymentMethodMidtrans,
	}}
	// Kredensial kosong pada database maupun environment.
	service := newTestService(trips, &fakePaymentSettings{settings: &domain.PaymentSettings{}},
		Options{Logger: loggerBisu()})

	_, err := service.CreateIntent(context.Background(), "trip-1", "penumpang-1", domain.MidtransChannelQRIS)
	apiErr := domain.AsAPIError(err)
	if apiErr.Status != http.StatusConflict {
		t.Fatalf("status = %d, ingin 409", apiErr.Status)
	}
	if strings.Contains(apiErr.Message, "500") {
		t.Fatalf("pesan tidak boleh menandakan galat server: %q", apiErr.Message)
	}
}

// midtransSignature menghitung signature_key sesuai aturan Midtrans:
// sha512(order_id + status_code + gross_amount + server_key) dalam heksadesimal.
func midtransSignature(orderID, statusCode, grossAmount, serverKey string) string {
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return hex.EncodeToString(sum[:])
}

func TestServiceProcessNotificationSignatureValid(t *testing.T) {
	const (
		serverKey   = "SB-Mid-server-uji"
		orderID     = "TRIP-abcdef12-1700000000"
		statusCode  = "200"
		grossAmount = "25000.00"
	)
	trips := &fakeTripRepo{trip: &domain.Trip{
		ID: "trip-1", PaymentOrderID: orderID, PaymentStatus: domain.PaymentStatusPending,
	}}
	settings := &fakePaymentSettings{settings: &domain.PaymentSettings{MidtransServerKey: serverKey}}
	service := newTestService(trips, settings, Options{Logger: loggerBisu()})

	err := service.ProcessNotification(context.Background(), Notification{
		OrderID:           orderID,
		StatusCode:        statusCode,
		GrossAmount:       grossAmount,
		SignatureKey:      midtransSignature(orderID, statusCode, grossAmount, serverKey),
		TransactionStatus: "settlement",
	})
	if err != nil {
		t.Fatalf("ProcessNotification mengembalikan galat: %v", err)
	}
	if !trips.statusSetCalled || trips.statusSet != domain.PaymentStatusPaid {
		t.Fatalf("status tersimpan = %q (dipanggil=%v), ingin PAID", trips.statusSet, trips.statusSetCalled)
	}
}

func TestServiceProcessNotificationSignatureTidakValid(t *testing.T) {
	const (
		serverKey   = "SB-Mid-server-uji"
		orderID     = "TRIP-abcdef12-1700000000"
		statusCode  = "200"
		grossAmount = "25000.00"
	)
	trips := &fakeTripRepo{trip: &domain.Trip{
		ID: "trip-1", PaymentOrderID: orderID, PaymentStatus: domain.PaymentStatusPending,
	}}
	settings := &fakePaymentSettings{settings: &domain.PaymentSettings{MidtransServerKey: serverKey}}
	service := newTestService(trips, settings, Options{Logger: loggerBisu()})

	err := service.ProcessNotification(context.Background(), Notification{
		OrderID:           orderID,
		StatusCode:        statusCode,
		GrossAmount:       grossAmount,
		SignatureKey:      "0000000000000000000000000000000000000000000000000000000000000000",
		TransactionStatus: "settlement",
	})
	if domain.AsAPIError(err).Status != http.StatusUnauthorized {
		t.Fatalf("status = %d, ingin 401", domain.AsAPIError(err).Status)
	}
	if trips.statusSetCalled {
		t.Fatal("status tidak boleh diubah saat signature tidak valid")
	}
}

func TestServiceProcessNotificationIdempoten(t *testing.T) {
	const (
		serverKey   = "SB-Mid-server-uji"
		orderID     = "TRIP-abcdef12-1700000000"
		statusCode  = "200"
		grossAmount = "25000.00"
	)
	// Status sudah PAID (final); notifikasi lanjutan harus diabaikan.
	trips := &fakeTripRepo{trip: &domain.Trip{
		ID: "trip-1", PaymentOrderID: orderID, PaymentStatus: domain.PaymentStatusPaid,
	}}
	settings := &fakePaymentSettings{settings: &domain.PaymentSettings{MidtransServerKey: serverKey}}
	service := newTestService(trips, settings, Options{Logger: loggerBisu()})

	err := service.ProcessNotification(context.Background(), Notification{
		OrderID:           orderID,
		StatusCode:        statusCode,
		GrossAmount:       grossAmount,
		SignatureKey:      midtransSignature(orderID, statusCode, grossAmount, serverKey),
		TransactionStatus: "settlement",
	})
	if err != nil {
		t.Fatalf("ProcessNotification mengembalikan galat: %v", err)
	}
	if trips.statusSetCalled {
		t.Fatal("status final tidak boleh diubah oleh notifikasi lanjutan")
	}
}

func TestMapTransactionStatus(t *testing.T) {
	cases := []struct {
		transactionStatus string
		fraudStatus       string
		want              domain.PaymentStatus
		ok                bool
	}{
		{"capture", "", domain.PaymentStatusPaid, true},
		{"capture", "challenge", domain.PaymentStatusPending, true},
		{"settlement", "", domain.PaymentStatusPaid, true},
		{"pending", "", domain.PaymentStatusPending, true},
		{"deny", "", domain.PaymentStatusFailed, true},
		{"cancel", "", domain.PaymentStatusFailed, true},
		{"expire", "", domain.PaymentStatusFailed, true},
		{"failure", "", domain.PaymentStatusFailed, true},
		{"status-asing", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.transactionStatus+"/"+tc.fraudStatus, func(t *testing.T) {
			got, ok := MapTransactionStatus(tc.transactionStatus, tc.fraudStatus)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("MapTransactionStatus(%q, %q) = (%q, %v), ingin (%q, %v)",
					tc.transactionStatus, tc.fraudStatus, got, ok, tc.want, tc.ok)
			}
		})
	}
}
