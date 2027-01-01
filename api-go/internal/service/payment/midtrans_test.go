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
