package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ---------------------------------------------------------------------------
// Voucher
// ---------------------------------------------------------------------------

type voucherDTO struct {
	ID            string              `json:"id"`
	Code          string              `json:"code"`
	Description   string              `json:"description"`
	DiscountType  domain.DiscountType `json:"discount_type"`
	DiscountValue int64               `json:"discount_value"`
	MaxDiscount   int64               `json:"max_discount"`
	MinFare       int64               `json:"min_fare"`
	Quota         int                 `json:"quota"`
	UsedCount     int                 `json:"used_count"`
	StartsAt      *time.Time          `json:"starts_at,omitempty"`
	EndsAt        *time.Time          `json:"ends_at,omitempty"`
	Active        bool                `json:"active"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

// voucherPageDTO adalah respons daftar voucher admin yang terpaginasi.
type voucherPageDTO struct {
	Items  []voucherDTO `json:"items"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

// voucherPreviewDTO adalah hasil pemeriksaan kode voucher oleh penumpang.
type voucherPreviewDTO struct {
	Code          string              `json:"code"`
	Description   string              `json:"description"`
	DiscountType  domain.DiscountType `json:"discount_type"`
	DiscountValue int64               `json:"discount_value"`
	DiscountIDR   int64               `json:"discount_idr"`
	TotalIDR      int64               `json:"total_idr"`
}

func toVoucherDTO(v domain.Voucher) voucherDTO {
	return voucherDTO{
		ID:            v.ID,
		Code:          v.Code,
		Description:   v.Description,
		DiscountType:  v.DiscountType,
		DiscountValue: v.DiscountValue,
		MaxDiscount:   v.MaxDiscount,
		MinFare:       v.MinFare,
		Quota:         v.Quota,
		UsedCount:     v.UsedCount,
		StartsAt:      v.StartsAt,
		EndsAt:        v.EndsAt,
		Active:        v.Active,
		CreatedAt:     v.CreatedAt,
		UpdatedAt:     v.UpdatedAt,
	}
}

func toVoucherDTOs(items []domain.Voucher) []voucherDTO {
	out := make([]voucherDTO, 0, len(items))
	for _, item := range items {
		out = append(out, toVoucherDTO(item))
	}
	return out
}
