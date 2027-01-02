package payment

import (
	"bytes"
	"context"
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

// Klien Midtrans Core API (/v2/charge). Dipakai untuk kanal bank transfer
// (BRI/BNI/Permata/CIMB), Mandiri e-channel, dan QRIS. Kanal DANA tidak
// didukung Core API sehingga tetap memakai Snap (lihat midtrans.go).

const (
	// coreSandboxBaseURL dan coreProductionBaseURL adalah host Core API Midtrans.
	coreSandboxBaseURL    = "https://api.sandbox.midtrans.com"
	coreProductionBaseURL = "https://api.midtrans.com"
	// coreChargePath adalah endpoint pembuatan transaksi Core API.
	coreChargePath = "/v2/charge"
	// coreTimeout membatasi lama menunggu balasan Core API.
	coreTimeout = 10 * time.Second
	// coreErrorSnippetMax membatasi panjang potongan body galat Midtrans yang
	// dicantumkan pada log.
	coreErrorSnippetMax = 300
)

// CoreChargeParams adalah input pembuatan transaksi Core API.
type CoreChargeParams struct {
	OrderID       string
	GrossAmount   int64
	Channel       domain.MidtransChannel
	CustomerName  string
	CustomerPhone string
}

// CoreChargeResult adalah hasil pembuatan transaksi Core API.
type CoreChargeResult struct {
	PaymentType string
	// Number adalah nomor Virtual Account (bank) atau bill key (Mandiri).
	Number string
	// BillerCode adalah kode biller Mandiri; kosong untuk kanal lain.
	BillerCode string
	// QRURL adalah tautan gambar QR untuk kanal QRIS.
	QRURL string
	// ExpiresAt adalah waktu kedaluwarsa pembayaran bila dikembalikan Midtrans.
	ExpiresAt *time.Time
}

// CoreClient adalah antarmuka klien Core API. Dibuat kecil agar mudah diganti
// fake pada pengujian tanpa menyentuh jaringan.
type CoreClient interface {
	Charge(ctx context.Context, params CoreChargeParams) (CoreChargeResult, error)
}

// CoreClientFactory membangun klien Core API untuk mode dan server key tertentu.
type CoreClientFactory func(mode domain.MidtransMode, serverKey string) CoreClient

// CoreBaseURLForMode mengembalikan host Core API sesuai lingkungan Midtrans.
func CoreBaseURLForMode(mode domain.MidtransMode) string {
	if mode == domain.MidtransModeProduction {
		return coreProductionBaseURL
	}
	return coreSandboxBaseURL
}

// NewCoreClientFactory mengembalikan factory klien Core API berbasis HTTP.
func NewCoreClientFactory(log *slog.Logger) CoreClientFactory {
	if log == nil {
		log = slog.Default()
	}
	client := &http.Client{Timeout: coreTimeout}
	return func(mode domain.MidtransMode, serverKey string) CoreClient {
		return &coreCharge{
			baseURL:   CoreBaseURLForMode(mode),
			serverKey: serverKey,
			http:      client,
			log:       log,
		}
	}
}

// coreCharge adalah klien HTTP Core API Midtrans.
type coreCharge struct {
	baseURL   string
	serverKey string
	http      *http.Client
	log       *slog.Logger
}

// coreRequest adalah body minimal permintaan /v2/charge.
type coreRequest struct {
	PaymentType        string                `json:"payment_type"`
	TransactionDetails coreTransactionDetail `json:"transaction_details"`
	BankTransfer       *coreBankTransfer     `json:"bank_transfer,omitempty"`
	EChannel           *coreEChannel         `json:"echannel,omitempty"`
	QRIS               *coreQRIS             `json:"qris,omitempty"`
	CustomerDetails    *coreCustomerDetails  `json:"customer_details,omitempty"`
}

type coreTransactionDetail struct {
	OrderID     string `json:"order_id"`
	GrossAmount int64  `json:"gross_amount"`
}

type coreBankTransfer struct {
	Bank string `json:"bank"`
}

type coreEChannel struct {
	BillInfo1 string `json:"bill_info1"`
	BillInfo2 string `json:"bill_info2"`
}

type coreQRIS struct {
	Acquirer string `json:"acquirer"`
}

type coreCustomerDetails struct {
	FirstName string `json:"first_name,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

// coreResponse memuat field balasan /v2/charge yang kami pakai.
type coreResponse struct {
	PaymentType       string `json:"payment_type"`
	TransactionStatus string `json:"transaction_status"`
	StatusMessage     string `json:"status_message"`
	ExpiryTime        string `json:"expiry_time"`
	VANumbers         []struct {
		Bank     string `json:"bank"`
		VANumber string `json:"va_number"`
	} `json:"va_numbers"`
	PermataVANumber string `json:"permata_va_number"`
	BillKey         string `json:"bill_key"`
	BillerCode      string `json:"biller_code"`
	Actions         []struct {
		Name   string `json:"name"`
		Method string `json:"method"`
		URL    string `json:"url"`
	} `json:"actions"`
	ErrorMessages []string `json:"error_messages"`
}

// Charge membuat transaksi Core API untuk satu order sesuai kanal yang dipilih.
// Galat yang dikembalikan informatif namun tidak pernah memuat server key.
func (c *coreCharge) Charge(ctx context.Context, params CoreChargeParams) (CoreChargeResult, error) {
	body, err := buildCoreRequest(params)
	if err != nil {
		return CoreChargeResult{}, err
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return CoreChargeResult{}, fmt.Errorf("susun permintaan Core API: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+coreChargePath, bytes.NewReader(payload))
	if err != nil {
		return CoreChargeResult{}, fmt.Errorf("susun permintaan Core API: %w", err)
	}
	// Core API memakai Basic auth base64(serverKey + ":"), sama seperti Snap.
	req.Header.Set("Authorization", "Basic "+basicAuth(c.serverKey))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		c.warn(err)
		return CoreChargeResult{}, fmt.Errorf("panggil Core API: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		c.warn(err)
		return CoreChargeResult{}, fmt.Errorf("baca balasan Core API: %w", err)
	}

	var parsed coreResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		c.warn(err)
		return CoreChargeResult{}, fmt.Errorf("balasan Core API tidak valid: %w", err)
	}
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("Core API menolak transaksi (status %d): %s", resp.StatusCode, coreErrorMessage(parsed, raw))
		c.warn(err)
		return CoreChargeResult{}, err
	}
	result := parseCoreCharge(params.Channel, parsed)
	if result.Number == "" && result.QRURL == "" {
		err := errors.New("Core API tidak mengembalikan instruksi pembayaran")
		c.warn(err)
		return CoreChargeResult{}, err
	}
	return result, nil
}

func (c *coreCharge) warn(err error) {
	// host dan key_env memudahkan mengenali ketidakcocokan mode dan kunci:
	// kunci Sandbox hanya berlaku pada host sandbox, dan sebaliknya. key_env
	// hanya menandai lingkungan asal kunci, bukan nilainya.
	c.log.Warn("permintaan Core API gagal",
		"error", err,
		"host", c.baseURL,
		"key_env", keyEnvironment(c.serverKey),
	)
}

// keyEnvironment menebak lingkungan asal Server Key Midtrans dari awalannya.
// Nilainya dipakai semata untuk log diagnostik sehingga ketidakcocokan mode
// langsung terlihat tanpa mengungkap kunci rahasia.
func keyEnvironment(serverKey string) string {
	switch {
	case strings.HasPrefix(serverKey, "SB-Mid-"):
		return "sandbox"
	case strings.HasPrefix(serverKey, "Mid-"):
		return "production"
	default:
		return "unknown"
	}
}

// buildCoreRequest menyusun body /v2/charge sesuai kanal. Mengembalikan galat
// untuk kanal yang tidak didukung Core API (mis. DANA).
func buildCoreRequest(params CoreChargeParams) (coreRequest, error) {
	body := coreRequest{
		TransactionDetails: coreTransactionDetail{
			OrderID:     params.OrderID,
			GrossAmount: params.GrossAmount,
		},
	}
	if name := strings.TrimSpace(params.CustomerName); name != "" || strings.TrimSpace(params.CustomerPhone) != "" {
		body.CustomerDetails = &coreCustomerDetails{
			FirstName: name,
			Phone:     strings.TrimSpace(params.CustomerPhone),
		}
	}
	switch params.Channel {
	case domain.MidtransChannelQRIS:
		body.PaymentType = "qris"
		body.QRIS = &coreQRIS{Acquirer: "gopay"}
	case domain.MidtransChannelMandiri:
		body.PaymentType = "echannel"
		body.EChannel = &coreEChannel{BillInfo1: "Pembayaran", BillInfo2: "Taksi Talaud"}
	case domain.MidtransChannelBRI:
		body.PaymentType = "bank_transfer"
		body.BankTransfer = &coreBankTransfer{Bank: "bri"}
	case domain.MidtransChannelBNI:
		body.PaymentType = "bank_transfer"
		body.BankTransfer = &coreBankTransfer{Bank: "bni"}
	case domain.MidtransChannelPermata:
		body.PaymentType = "bank_transfer"
		body.BankTransfer = &coreBankTransfer{Bank: "permata"}
	case domain.MidtransChannelCIMB:
		body.PaymentType = "bank_transfer"
		body.BankTransfer = &coreBankTransfer{Bank: "cimb"}
	default:
		return coreRequest{}, fmt.Errorf("kanal %s tidak didukung Core API", params.Channel)
	}
	return body, nil
}

// parseCoreCharge memetakan balasan Core API menjadi instruksi pembayaran.
func parseCoreCharge(channel domain.MidtransChannel, resp coreResponse) CoreChargeResult {
	result := CoreChargeResult{PaymentType: resp.PaymentType, ExpiresAt: parseMidtransExpiry(resp.ExpiryTime)}
	switch channel {
	case domain.MidtransChannelQRIS:
		result.QRURL = pickQRURL(resp)
	case domain.MidtransChannelMandiri:
		result.Number = strings.TrimSpace(resp.BillKey)
		result.BillerCode = strings.TrimSpace(resp.BillerCode)
	case domain.MidtransChannelPermata:
		result.Number = strings.TrimSpace(resp.PermataVANumber)
	default:
		// Bank transfer lain (BRI/BNI/CIMB) mengembalikan daftar va_numbers.
		if len(resp.VANumbers) > 0 {
			result.Number = strings.TrimSpace(resp.VANumbers[0].VANumber)
		}
	}
	return result
}

// pickQRURL memilih tautan gambar QR dari daftar actions Midtrans, memprioritaskan
// versi v2 bila tersedia.
func pickQRURL(resp coreResponse) string {
	fallback := ""
	for _, action := range resp.Actions {
		switch action.Name {
		case "generate-qr-code-v2":
			if url := strings.TrimSpace(action.URL); url != "" {
				return url
			}
		case "generate-qr-code":
			if url := strings.TrimSpace(action.URL); url != "" && fallback == "" {
				fallback = url
			}
		}
	}
	return fallback
}

// parseMidtransExpiry mengurai expiry_time Midtrans (zona WIB, format
// "2006-01-02 15:04:05"). Mengembalikan nil bila kosong atau tidak dikenali.
func parseMidtransExpiry(raw string) *time.Time {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil
	}
	layout := "2006-01-02 15:04:05"
	if at, err := time.ParseInLocation(layout, value, midtransLocation); err == nil {
		return &at
	}
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return &at
	}
	return nil
}

// midtransLocation adalah zona waktu Midtrans (GMT+7).
var midtransLocation = time.FixedZone("WIB", 7*60*60)

// coreErrorMessage mengambil pesan galat dari balasan Core API. Bila Midtrans
// tidak mengirim pesan terstruktur (mis. 401 karena kredensial tidak cocok
// dengan lingkungan), potongan body mentah disertakan agar penyebabnya terlihat
// di log. Nilai ini tidak pernah diteruskan ke klien.
func coreErrorMessage(resp coreResponse, raw []byte) string {
	if len(resp.ErrorMessages) > 0 {
		return strings.Join(resp.ErrorMessages, "; ")
	}
	if msg := strings.TrimSpace(resp.StatusMessage); msg != "" {
		return msg
	}
	if snippet := strings.TrimSpace(string(raw)); snippet != "" {
		if len(snippet) > coreErrorSnippetMax {
			snippet = snippet[:coreErrorSnippetMax]
		}
		return snippet
	}
	return "tidak ada detail"
}
