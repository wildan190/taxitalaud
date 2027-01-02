package domain

import (
	"context"
	"time"
)

// Poin bonus: setiap kelipatan Rp10.000 transaksi memberi 10 poin, dan 1 poin
// bernilai Rp1 saat ditukar untuk memotong harga. Poin hanya mengurangi yang
// dibayar penumpang; driver tetap menerima tarif penuh.
const (
	// PointIncrementIDR adalah besar transaksi yang menjadi kelipatan poin.
	PointIncrementIDR int64 = 10000
	// PointPerIncrement adalah jumlah poin per kelipatan transaksi.
	PointPerIncrement int64 = 10
	// PointValueIDR adalah nilai tukar satu poin dalam rupiah.
	PointValueIDR int64 = 1
)

// Alasan mutasi poin (dipakai pada riwayat).
const (
	PointReasonTripBonus    = "BONUS_TRIP"
	PointReasonRedeem       = "REDEEM"
	PointReasonCancelRefund = "PENGEMBALIAN"
)

// EarnedPoints menghitung poin yang diperoleh dari sebuah transaksi:
// floor(amount / 10.000) * 10.
func EarnedPoints(amountIDR int64) int64 {
	if amountIDR <= 0 {
		return 0
	}
	return (amountIDR / PointIncrementIDR) * PointPerIncrement
}

// PointAccount adalah saldo poin bonus milik seorang pengguna.
type PointAccount struct {
	UserID    string
	Balance   int64
	UpdatedAt time.Time
}

// PointEntry adalah satu mutasi poin untuk keperluan riwayat.
type PointEntry struct {
	ID        int64     `json:"id"`
	TripID    string    `json:"trip_id,omitempty"`
	Delta     int64     `json:"delta"`
	Reason    string    `json:"reason"`
	Balance   int64     `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}

// PointRepository adalah port saldo poin bonus pengguna.
type PointRepository interface {
	// Get mengambil saldo poin; membuat akun kosong bila belum ada.
	Get(ctx context.Context, userID string) (*PointAccount, error)
	// Credit menambah poin dan mencatat mutasi; mengembalikan saldo terbaru.
	Credit(ctx context.Context, userID string, amount int64, tripID, reason string) (*PointAccount, error)
	// Debit mengurangi poin (gagal bila tidak mencukupi) dan mencatat mutasi.
	Debit(ctx context.Context, userID string, amount int64, tripID, reason string) (*PointAccount, error)
	// History mengambil riwayat mutasi poin; mengembalikan baris dan total.
	History(ctx context.Context, userID string, limit, offset int) ([]PointEntry, int, error)
}
