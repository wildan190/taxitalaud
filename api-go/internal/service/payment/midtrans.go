// Package payment mengintegrasikan pembayaran daring Midtrans Snap dan
// memproses notifikasi webhook-nya untuk perjalanan Taxi Talaud.
package payment

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

const (
	// sandboxBaseURL dan productionBaseURL adalah host Snap Midtrans.
	sandboxBaseURL    = "https://app.sandbox.midtrans.com"
	productionBaseURL = "https://app.midtrans.com"
	// snapTransactionsPath adalah endpoint pembuatan transaksi Snap.
	snapTransactionsPath = "/snap/v1/transactions"
	// snapTimeout membatasi lama menunggu balasan Snap agar request pengguna
	// tidak tertahan saat layanan pembayaran lambat atau tidak tersedia.
	snapTimeout = 10 * time.Second
	// maxResponseBytes membatasi ukuran balasan yang dibaca.
	maxResponseBytes = 1 << 20
)

// TransactionParams adalah input pembuatan transaksi Snap.
type TransactionParams struct {
	OrderID       string
	GrossAmount   int64
	CustomerName  string
	CustomerPhone string
	// EnabledPayments membatasi kanal yang ditawarkan halaman Snap (mis. ["dana"]).
	// Kosong berarti Snap menampilkan seluruh kanal yang aktif di akun.
	EnabledPayments []string
}

// TransactionResult adalah hasil pembuatan transaksi Snap.
type TransactionResult struct {
	Token       string
	RedirectURL string
}

// SnapClient adalah antarmuka klien Snap. Antarmuka sengaja dibuat kecil agar
// mudah diganti fake pada pengujian tanpa menyentuh jaringan.
type SnapClient interface {
	CreateTransaction(ctx context.Context, params TransactionParams) (TransactionResult, error)
}

// SnapClientFactory membangun klien Snap untuk mode dan server key tertentu.
// Server key dapat berasal dari konfigurasi database (diisi admin) atau dari
// environment, sehingga klien dibangun saat transaksi akan dibuat.
type SnapClientFactory func(mode domain.MidtransMode, serverKey string) SnapClient

// BaseURLForMode mengembalikan host Snap sesuai lingkungan Midtrans.
func BaseURLForMode(mode domain.MidtransMode) string {
	if mode == domain.MidtransModeProduction {
		return productionBaseURL
	}
	return sandboxBaseURL
}

// NewSnapClientFactory mengembalikan factory klien Snap berbasis HTTP.
func NewSnapClientFactory(log *slog.Logger) SnapClientFactory {
	if log == nil {
		log = slog.Default()
	}
	// Satu http.Client dibagi agar koneksi dapat dipakai ulang.
	client := &http.Client{Timeout: snapTimeout}
	return func(mode domain.MidtransMode, serverKey string) SnapClient {
		return &snap{
			baseURL:   BaseURLForMode(mode),
			serverKey: serverKey,
			http:      client,
			log:       log,
		}
	}
}

// snap adalah klien HTTP Snap Midtrans.
type snap struct {
	baseURL   string
	serverKey string
	http      *http.Client
	log       *slog.Logger
}

// snapRequest adalah body minimal permintaan pembuatan transaksi Snap.
type snapRequest struct {
	TransactionDetails snapTransactionDetails `json:"transaction_details"`
	CustomerDetails    *snapCustomerDetails   `json:"customer_details,omitempty"`
	EnabledPayments    []string               `json:"enabled_payments,omitempty"`
}

type snapTransactionDetails struct {
	OrderID     string `json:"order_id"`
	GrossAmount int64  `json:"gross_amount"`
}

type snapCustomerDetails struct {
	FirstName string `json:"first_name,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

// snapResponse memuat field balasan Snap yang kami pakai.
type snapResponse struct {
	Token         string   `json:"token"`
	RedirectURL   string   `json:"redirect_url"`
	ErrorMessages []string `json:"error_messages"`
}

// CreateTransaction memanggil Snap dan mengembalikan token serta redirect URL.
// Galat yang dikembalikan informatif namun tidak pernah memuat server key.
func (s *snap) CreateTransaction(ctx context.Context, params TransactionParams) (TransactionResult, error) {
	body := snapRequest{
		TransactionDetails: snapTransactionDetails{
			OrderID:     params.OrderID,
			GrossAmount: params.GrossAmount,
		},
		EnabledPayments: params.EnabledPayments,
	}
	if name := strings.TrimSpace(params.CustomerName); name != "" || strings.TrimSpace(params.CustomerPhone) != "" {
		body.CustomerDetails = &snapCustomerDetails{
			FirstName: name,
			Phone:     strings.TrimSpace(params.CustomerPhone),
		}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return TransactionResult{}, fmt.Errorf("susun permintaan Snap: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+snapTransactionsPath, bytes.NewReader(payload))
	if err != nil {
		return TransactionResult{}, fmt.Errorf("susun permintaan Snap: %w", err)
	}
	// Snap memakai Basic auth dengan format base64(serverKey + ":").
	req.Header.Set("Authorization", "Basic "+basicAuth(s.serverKey))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.http.Do(req)
	if err != nil {
		s.warn(err)
		return TransactionResult{}, fmt.Errorf("panggil Snap: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		s.warn(err)
		return TransactionResult{}, fmt.Errorf("baca balasan Snap: %w", err)
	}

	var parsed snapResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		s.warn(err)
		return TransactionResult{}, fmt.Errorf("balasan Snap tidak valid: %w", err)
	}
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("Snap menolak transaksi (status %d): %s", resp.StatusCode, snapErrorMessage(parsed))
		s.warn(err)
		return TransactionResult{}, err
	}
	if parsed.Token == "" || parsed.RedirectURL == "" {
		err := errors.New("Snap tidak mengembalikan token transaksi")
		s.warn(err)
		return TransactionResult{}, err
	}
	return TransactionResult{Token: parsed.Token, RedirectURL: parsed.RedirectURL}, nil
}

func (s *snap) warn(err error) {
	s.log.Warn("permintaan Snap gagal", "error", err)
}

// basicAuth menyusun kredensial Basic Snap: base64(serverKey + ":").
func basicAuth(serverKey string) string {
	return base64.StdEncoding.EncodeToString([]byte(serverKey + ":"))
}

// snapErrorMessage mengambil pesan galat dari balasan Snap bila ada.
func snapErrorMessage(resp snapResponse) string {
	if len(resp.ErrorMessages) > 0 {
		return strings.Join(resp.ErrorMessages, "; ")
	}
	return "tidak ada detail"
}
