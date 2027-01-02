package domain

import (
	"strings"
	"time"
)

// PaymentMethod adalah metode pembayaran yang dipilih penumpang saat memesan.
type PaymentMethod string

const (
	// PaymentMethodCash dibayar tunai langsung kepada driver.
	PaymentMethodCash PaymentMethod = "CASH"
	// PaymentMethodMidtrans dibayar daring melalui Midtrans.
	PaymentMethodMidtrans PaymentMethod = "MIDTRANS"
	// PaymentMethodWallet dibayar memakai saldo dompet penumpang.
	PaymentMethodWallet PaymentMethod = "WALLET"
)

// AllPaymentMethods memuat seluruh metode pembayaran yang didukung.
var AllPaymentMethods = []PaymentMethod{PaymentMethodCash, PaymentMethodMidtrans, PaymentMethodWallet}

// Valid melaporkan apakah metode pembayaran dikenal.
func (m PaymentMethod) Valid() bool {
	for _, candidate := range AllPaymentMethods {
		if candidate == m {
			return true
		}
	}
	return false
}

// ParsePaymentMethod mengubah string menjadi PaymentMethod.
func ParsePaymentMethod(raw string) (PaymentMethod, error) {
	value := PaymentMethod(strings.ToUpper(strings.TrimSpace(raw)))
	if !value.Valid() {
		return "", ErrValidation("metode pembayaran harus CASH, MIDTRANS, atau WALLET")
	}
	return value, nil
}

// MidtransMode adalah lingkungan Midtrans yang dipakai.
type MidtransMode string

const (
	// MidtransModeSandbox memakai lingkungan uji Midtrans.
	MidtransModeSandbox MidtransMode = "SANDBOX"
	// MidtransModeProduction memakai lingkungan produksi Midtrans.
	MidtransModeProduction MidtransMode = "PRODUCTION"
)

// AllMidtransModes memuat seluruh mode Midtrans yang didukung.
var AllMidtransModes = []MidtransMode{MidtransModeSandbox, MidtransModeProduction}

// Valid melaporkan apakah mode Midtrans dikenal.
func (m MidtransMode) Valid() bool {
	for _, candidate := range AllMidtransModes {
		if candidate == m {
			return true
		}
	}
	return false
}

// PaymentStatus adalah status pembayaran daring sebuah perjalanan.
type PaymentStatus string

const (
	// PaymentStatusNone berarti belum ada transaksi daring (mis. pembayaran tunai).
	PaymentStatusNone PaymentStatus = "NONE"
	// PaymentStatusPending menandai transaksi menunggu penyelesaian pembayaran.
	PaymentStatusPending PaymentStatus = "PENDING"
	// PaymentStatusPaid menandai pembayaran berhasil diselesaikan.
	PaymentStatusPaid PaymentStatus = "PAID"
	// PaymentStatusFailed menandai pembayaran yang gagal, dibatalkan, atau kedaluwarsa.
	PaymentStatusFailed PaymentStatus = "FAILED"
)

// AllPaymentStatuses memuat seluruh status pembayaran yang didukung.
var AllPaymentStatuses = []PaymentStatus{
	PaymentStatusNone, PaymentStatusPending, PaymentStatusPaid, PaymentStatusFailed,
}

// Valid melaporkan apakah status pembayaran dikenal.
func (s PaymentStatus) Valid() bool {
	for _, candidate := range AllPaymentStatuses {
		if candidate == s {
			return true
		}
	}
	return false
}

// IsFinal melaporkan apakah status pembayaran sudah berakhir dan tidak boleh
// berubah lagi (notifikasi webhook berikutnya harus diabaikan).
func (s PaymentStatus) IsFinal() bool {
	return s == PaymentStatusPaid || s == PaymentStatusFailed
}

// PaymentSettings adalah konfigurasi pembayaran yang diatur admin.
type PaymentSettings struct {
	CashActive         bool
	MidtransActive     bool
	WalletActive       bool
	MidtransServerKey  string
	MidtransClientKey  string
	MidtransMerchantID string
	MidtransMode       MidtransMode
	UpdatedBy          string
	UpdatedAt          time.Time
}

// Methods mengembalikan metode pembayaran yang aktif sesuai urutan tampilan.
func (p PaymentSettings) Methods() []PaymentMethod {
	methods := make([]PaymentMethod, 0, len(AllPaymentMethods))
	if p.WalletActive {
		methods = append(methods, PaymentMethodWallet)
	}
	if p.CashActive {
		methods = append(methods, PaymentMethodCash)
	}
	if p.MidtransActive {
		methods = append(methods, PaymentMethodMidtrans)
	}
	return methods
}

// Allow melaporkan apakah sebuah metode pembayaran sedang dapat dipakai.
func (p PaymentSettings) Allow(method PaymentMethod) bool {
	switch method {
	case PaymentMethodCash:
		return p.CashActive
	case PaymentMethodMidtrans:
		return p.MidtransActive
	case PaymentMethodWallet:
		return p.WalletActive
	default:
		return false
	}
}

// Validate memastikan konfigurasi pembayaran konsisten sebelum disimpan.
func (p PaymentSettings) Validate() error {
	if !p.CashActive && !p.MidtransActive && !p.WalletActive {
		return ErrValidation("minimal satu metode pembayaran harus aktif")
	}
	if !p.MidtransMode.Valid() {
		return ErrValidation("mode Midtrans harus SANDBOX atau PRODUCTION")
	}
	if !p.MidtransActive {
		return nil
	}
	if strings.TrimSpace(p.MidtransServerKey) == "" {
		return ErrValidation("server key Midtrans wajib diisi bila Midtrans aktif")
	}
	if strings.TrimSpace(p.MidtransClientKey) == "" {
		return ErrValidation("client key Midtrans wajib diisi bila Midtrans aktif")
	}
	if strings.TrimSpace(p.MidtransMerchantID) == "" {
		return ErrValidation("merchant id Midtrans wajib diisi bila Midtrans aktif")
	}
	return nil
}
