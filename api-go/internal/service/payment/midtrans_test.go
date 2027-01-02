package payment

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// loggerBisu mengembalikan logger yang membuang seluruh output agar pengujian
// tidak berisik.
func loggerBisu() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// newTestSnap membangun klien Snap yang menunjuk ke server uji. Klien dibuat
// langsung (bukan lewat factory) agar base URL dapat diarahkan ke httptest.
func newTestSnap(serverURL, serverKey string, client *http.Client) *snap {
	if client == nil {
		client = &http.Client{Timeout: snapTimeout}
	}
	return &snap{baseURL: serverURL, serverKey: serverKey, http: client, log: loggerBisu()}
}

// newTestCore membangun klien Core API yang menunjuk ke server uji.
func newTestCore(serverURL, serverKey string, client *http.Client) *coreCharge {
	if client == nil {
		client = &http.Client{Timeout: coreTimeout}
	}
	return &coreCharge{baseURL: serverURL, serverKey: serverKey, http: client, log: loggerBisu()}
}

func TestSnapCreateTransactionSukses(t *testing.T) {
	const serverKey = "SB-Mid-server-uji"
	var (
		gotAuth string
		gotBody struct {
			TransactionDetails struct {
				OrderID     string `json:"order_id"`
				GrossAmount int64  `json:"gross_amount"`
			} `json:"transaction_details"`
		}
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("gagal membaca body permintaan: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"token":"snap-token-123","redirect_url":"https://app.sandbox.midtrans.com/snap/v3/redirection/snap-token-123"}`)
	}))
	defer server.Close()

	client := newTestSnap(server.URL, serverKey, nil)
	result, err := client.CreateTransaction(context.Background(), TransactionParams{
		OrderID:     "TRIP-abcdef12-1700000000",
		GrossAmount: 25000,
	})
	if err != nil {
		t.Fatalf("CreateTransaction mengembalikan galat: %v", err)
	}
	if result.Token != "snap-token-123" {
		t.Fatalf("token = %q, ingin %q", result.Token, "snap-token-123")
	}
	if result.RedirectURL == "" {
		t.Fatal("redirect_url kosong, ingin terisi")
	}
	// Snap memakai Basic auth base64(serverKey + ":").
	if want := "Basic " + basicAuth(serverKey); gotAuth != want {
		t.Fatalf("Authorization = %q, ingin %q", gotAuth, want)
	}
	if gotBody.TransactionDetails.OrderID != "TRIP-abcdef12-1700000000" {
		t.Fatalf("order_id = %q, ingin %q", gotBody.TransactionDetails.OrderID, "TRIP-abcdef12-1700000000")
	}
	if gotBody.TransactionDetails.GrossAmount != 25000 {
		t.Fatalf("gross_amount = %d, ingin 25000", gotBody.TransactionDetails.GrossAmount)
	}
}

func TestSnapCreateTransactionGagalStatusServer(t *testing.T) {
	const serverKey = "SB-Mid-server-rahasia"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"error_messages":["internal error"]}`)
	}))
	defer server.Close()

	client := newTestSnap(server.URL, serverKey, nil)
	_, err := client.CreateTransaction(context.Background(), TransactionParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000,
	})
	if err == nil {
		t.Fatal("CreateTransaction harus mengembalikan galat saat status server 500")
	}
	// Server key tidak boleh bocor pada pesan galat.
	if strings.Contains(err.Error(), serverKey) {
		t.Fatalf("pesan galat membocorkan server key: %v", err)
	}
	if !strings.Contains(err.Error(), "500") {
		t.Fatalf("pesan galat tidak memuat status HTTP: %v", err)
	}
}

func TestSnapCreateTransactionJSONRusak(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "bukan json")
	}))
	defer server.Close()

	client := newTestSnap(server.URL, "SB-Mid-server-uji", nil)
	if _, err := client.CreateTransaction(context.Background(), TransactionParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000,
	}); err == nil {
		t.Fatal("CreateTransaction harus mengembalikan galat saat balasan bukan JSON")
	}
}

func TestSnapCreateTransactionTokenKosong(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"token":"","redirect_url":""}`)
	}))
	defer server.Close()

	client := newTestSnap(server.URL, "SB-Mid-server-uji", nil)
	if _, err := client.CreateTransaction(context.Background(), TransactionParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000,
	}); err == nil {
		t.Fatal("CreateTransaction harus mengembalikan galat saat token kosong")
	}
}

func TestSnapCreateTransactionTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Balasan sengaja lambat agar klien menyerah lebih dulu.
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"token":"snap-token-123","redirect_url":"https://contoh"}`)
	}))
	defer server.Close()

	client := newTestSnap(server.URL, "SB-Mid-server-uji", &http.Client{Timeout: 30 * time.Millisecond})
	if _, err := client.CreateTransaction(context.Background(), TransactionParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000,
	}); err == nil {
		t.Fatal("CreateTransaction harus mengembalikan galat saat melewati tenggat")
	}
}

func TestSnapCreateTransactionEnabledPayments(t *testing.T) {
	var gotBody struct {
		EnabledPayments []string `json:"enabled_payments"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("gagal membaca body permintaan: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"token":"snap-token-123","redirect_url":"https://contoh"}`)
	}))
	defer server.Close()

	client := newTestSnap(server.URL, "SB-Mid-server-uji", nil)
	if _, err := client.CreateTransaction(context.Background(), TransactionParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000,
		EnabledPayments: []string{"dana"},
	}); err != nil {
		t.Fatalf("CreateTransaction mengembalikan galat: %v", err)
	}
	if len(gotBody.EnabledPayments) != 1 || gotBody.EnabledPayments[0] != "dana" {
		t.Fatalf("enabled_payments = %v, ingin [dana]", gotBody.EnabledPayments)
	}
}

func TestCoreChargeQRIS(t *testing.T) {
	const serverKey = "SB-Mid-server-uji"
	var (
		gotAuth string
		gotBody coreRequest
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("gagal membaca body permintaan: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"payment_type":"qris","transaction_status":"pending","expiry_time":"2027-01-03 18:00:00","actions":[{"name":"generate-qr-code","method":"GET","url":"https://api.sandbox.midtrans.com/v2/qris/abc/qr-code"}]}`)
	}))
	defer server.Close()

	client := newTestCore(server.URL, serverKey, nil)
	result, err := client.Charge(context.Background(), CoreChargeParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000, Channel: domain.MidtransChannelQRIS,
	})
	if err != nil {
		t.Fatalf("Charge mengembalikan galat: %v", err)
	}
	if gotBody.PaymentType != "qris" {
		t.Fatalf("payment_type = %q, ingin qris", gotBody.PaymentType)
	}
	if result.QRURL == "" {
		t.Fatal("qr_url kosong, ingin terisi")
	}
	if result.ExpiresAt == nil {
		t.Fatal("expires_at kosong, ingin terisi")
	}
	if want := "Basic " + basicAuth(serverKey); gotAuth != want {
		t.Fatalf("Authorization = %q, ingin %q", gotAuth, want)
	}
}

func TestCoreChargeBankTransferBNI(t *testing.T) {
	var gotBody coreRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("gagal membaca body permintaan: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"payment_type":"bank_transfer","transaction_status":"pending","va_numbers":[{"bank":"bni","va_number":"88081234567"}]}`)
	}))
	defer server.Close()

	client := newTestCore(server.URL, "SB-Mid-server-uji", nil)
	result, err := client.Charge(context.Background(), CoreChargeParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000, Channel: domain.MidtransChannelBNI,
	})
	if err != nil {
		t.Fatalf("Charge mengembalikan galat: %v", err)
	}
	if gotBody.BankTransfer == nil || gotBody.BankTransfer.Bank != "bni" {
		t.Fatalf("bank_transfer = %+v, ingin bank bni", gotBody.BankTransfer)
	}
	if result.Number != "88081234567" {
		t.Fatalf("number = %q, ingin 88081234567", result.Number)
	}
}

func TestCoreChargeMandiri(t *testing.T) {
	var gotBody coreRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("gagal membaca body permintaan: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"payment_type":"echannel","transaction_status":"pending","bill_key":"123456789","biller_code":"70012"}`)
	}))
	defer server.Close()

	client := newTestCore(server.URL, "SB-Mid-server-uji", nil)
	result, err := client.Charge(context.Background(), CoreChargeParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000, Channel: domain.MidtransChannelMandiri,
	})
	if err != nil {
		t.Fatalf("Charge mengembalikan galat: %v", err)
	}
	if gotBody.PaymentType != "echannel" {
		t.Fatalf("payment_type = %q, ingin echannel", gotBody.PaymentType)
	}
	if result.Number != "123456789" || result.BillerCode != "70012" {
		t.Fatalf("number/biller = %q/%q, ingin 123456789/70012", result.Number, result.BillerCode)
	}
}

func TestCoreChargeKanalTakDidukung(t *testing.T) {
	client := newTestCore("http://contoh.invalid", "SB-Mid-server-uji", nil)
	if _, err := client.Charge(context.Background(), CoreChargeParams{
		OrderID: "TOPUP-abcdef12-1700000000", GrossAmount: 50000, Channel: domain.MidtransChannelDANA,
	}); err == nil {
		t.Fatal("Charge harus mengembalikan galat untuk kanal DANA (bukan Core API)")
	}
}

func TestCoreChargeStatusGagal(t *testing.T) {
	const serverKey = "SB-Mid-server-rahasia"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"error_messages":["internal error"]}`)
	}))
	defer server.Close()

	client := newTestCore(server.URL, serverKey, nil)
	_, err := client.Charge(context.Background(), CoreChargeParams{
		OrderID: "TRIP-abcdef12-1700000000", GrossAmount: 25000, Channel: domain.MidtransChannelBRI,
	})
	if err == nil {
		t.Fatal("Charge harus mengembalikan galat saat status server 500")
	}
	if strings.Contains(err.Error(), serverKey) {
		t.Fatalf("pesan galat membocorkan server key: %v", err)
	}
}
