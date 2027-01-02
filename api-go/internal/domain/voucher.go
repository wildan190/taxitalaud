package domain

import (
	"strings"
	"time"
)

// DiscountType membedakan jenis potongan voucher.
type DiscountType string

const (
	// DiscountPercent memotong tarif sebesar persen dari nilai diskon.
	DiscountPercent DiscountType = "PERCENT"
	// DiscountAmount memotong tarif sebesar nominal rupiah tetap.
	DiscountAmount DiscountType = "AMOUNT"
)

// Valid melaporkan apakah jenis diskon dikenal.
func (d DiscountType) Valid() bool {
	return d == DiscountPercent || d == DiscountAmount
}

// ParseDiscountType mengubah string menjadi DiscountType dan menolak nilai tak dikenal.
func ParseDiscountType(raw string) (DiscountType, error) {
	value := DiscountType(strings.ToUpper(strings.TrimSpace(raw)))
	if !value.Valid() {
		return "", ErrValidation("jenis diskon harus PERCENT atau AMOUNT")
	}
	return value, nil
}

// Voucher adalah kode diskon yang dibuat admin dan dipakai penumpang.
type Voucher struct {
	ID            string
	Code          string
	Description   string
	DiscountType  DiscountType
	DiscountValue int64
	// MaxDiscount membatasi potongan untuk diskon persen (0 = tanpa batas).
	MaxDiscount int64
	// MinFare adalah tarif minimum agar voucher dapat dipakai (0 = tanpa syarat).
	MinFare int64
	// Quota membatasi jumlah pemakaian (0 = tanpa batas).
	Quota     int
	UsedCount int
	StartsAt  *time.Time
	EndsAt    *time.Time
	Active    bool
	CreatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UsableAt memastikan voucher masih berlaku pada waktu tertentu.
func (v Voucher) UsableAt(now time.Time) error {
	if !v.Active {
		return ErrValidation("voucher sedang tidak aktif")
	}
	if v.StartsAt != nil && now.Before(*v.StartsAt) {
		return ErrValidation("voucher belum mulai berlaku")
	}
	if v.EndsAt != nil && now.After(*v.EndsAt) {
		return ErrValidation("voucher sudah kedaluwarsa")
	}
	if v.Quota > 0 && v.UsedCount >= v.Quota {
		return ErrValidation("kuota voucher sudah habis")
	}
	return nil
}

// DiscountFor menghitung besar potongan untuk sebuah tarif. Hasil tidak pernah
// melebihi tarif sehingga total tidak menjadi negatif.
func (v Voucher) DiscountFor(fareIDR int64) int64 {
	if fareIDR <= 0 || v.DiscountValue <= 0 {
		return 0
	}
	var discount int64
	switch v.DiscountType {
	case DiscountPercent:
		discount = fareIDR * v.DiscountValue / 100
		if v.MaxDiscount > 0 && discount > v.MaxDiscount {
			discount = v.MaxDiscount
		}
	case DiscountAmount:
		discount = v.DiscountValue
	}
	if discount < 0 {
		discount = 0
	}
	if discount > fareIDR {
		discount = fareIDR
	}
	return discount
}
