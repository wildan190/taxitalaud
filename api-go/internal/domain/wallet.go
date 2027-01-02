package domain

import (
	"strings"
	"time"
)

// Wallet adalah saldo dompet milik seorang pengguna (penumpang). Saldo
// ditambah melalui top-up Midtrans dan dipakai sebagai metode pembayaran
// perjalanan (WALLET).
type Wallet struct {
	UserID     string
	BalanceIDR int64
	UpdatedAt  time.Time
}

// TopUpStatus adalah status sebuah transaksi top-up saldo.
type TopUpStatus string

const (
	// TopUpStatusPending menandai transaksi menunggu pembayaran.
	TopUpStatusPending TopUpStatus = "PENDING"
	// TopUpStatusPaid menandai top-up berhasil dan saldo telah ditambahkan.
	TopUpStatusPaid TopUpStatus = "PAID"
	// TopUpStatusFailed menandai top-up gagal, dibatalkan, atau kedaluwarsa.
	TopUpStatusFailed TopUpStatus = "FAILED"
)

// AllTopUpStatuses memuat seluruh status top-up yang didukung.
var AllTopUpStatuses = []TopUpStatus{TopUpStatusPending, TopUpStatusPaid, TopUpStatusFailed}

// Valid melaporkan apakah status top-up dikenal.
func (s TopUpStatus) Valid() bool {
	for _, candidate := range AllTopUpStatuses {
		if candidate == s {
			return true
		}
	}
	return false
}

// IsFinal melaporkan apakah status top-up sudah berakhir dan tidak boleh
// berubah lagi (notifikasi webhook berikutnya harus diabaikan).
func (s TopUpStatus) IsFinal() bool {
	return s == TopUpStatusPaid || s == TopUpStatusFailed
}

// ParseTopUpStatus mengubah string menjadi TopUpStatus.
func ParseTopUpStatus(raw string) (TopUpStatus, error) {
	value := TopUpStatus(strings.ToUpper(strings.TrimSpace(raw)))
	if !value.Valid() {
		return "", ErrValidation("status top-up harus PENDING, PAID, atau FAILED")
	}
	return value, nil
}

// TopUp adalah transaksi penambahan saldo dompet melalui Midtrans.
type TopUp struct {
	ID             string
	UserID         string
	// UserName hanya diisi saat dibaca untuk keperluan tampilan panel admin.
	UserName       string
	OrderID        string
	GrossAmountIDR int64
	Status         TopUpStatus
	PaymentToken   string
	PaymentType    string
	// PaymentChannel, PaymentNumber, dan PaymentQRURL merinci instruksi
	// pembayaran Midtrans Core API (VA/bill/QR) untuk ditampilkan ke penumpang.
	PaymentChannel    string
	PaymentNumber     string
	PaymentBillerCode string
	PaymentQRURL      string
	PaymentExpiresAt  *time.Time
	PaidAt            *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// TopUpFilter membatasi daftar top-up yang diambil.
type TopUpFilter struct {
	UserID string
	Status TopUpStatus
	Limit  int
	Offset int
}

// MinTopUpIDR adalah nominal top-up minimum yang diterima.
const MinTopUpIDR = 10000
// MaxTopUpIDR adalah nominal top-up maksimum agar tetap wajar.
const MaxTopUpIDR = 10000000
