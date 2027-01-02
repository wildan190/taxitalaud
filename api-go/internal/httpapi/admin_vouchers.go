package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/admin"
)

// adminVouchers mengembalikan daftar voucher (termasuk nonaktif) untuk admin.
func (s *server) adminVouchers(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 200)
	offset := queryInt(r, "offset", 0, 0)

	items, total, err := s.deps.Admin.Vouchers(r.Context(), limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, voucherPageDTO{
		Items: toVoucherDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}

type adminVoucherBody struct {
	Code          string     `json:"code"`
	Description   string     `json:"description"`
	DiscountType  string     `json:"discount_type"`
	DiscountValue int64      `json:"discount_value"`
	MaxDiscount   int64      `json:"max_discount"`
	MinFare       int64      `json:"min_fare"`
	Quota         int        `json:"quota"`
	StartsAt      *time.Time `json:"starts_at"`
	EndsAt        *time.Time `json:"ends_at"`
	Active        *bool      `json:"active"`
}

func (b adminVoucherBody) input() admin.VoucherInput {
	return admin.VoucherInput{
		Code:          b.Code,
		Description:   b.Description,
		DiscountType:  b.DiscountType,
		DiscountValue: b.DiscountValue,
		MaxDiscount:   b.MaxDiscount,
		MinFare:       b.MinFare,
		Quota:         b.Quota,
		StartsAt:      b.StartsAt,
		EndsAt:        b.EndsAt,
		Active:        b.Active,
	}
}

// adminCreateVoucher membuat voucher baru. Hanya admin yang boleh mengakses.
func (s *server) adminCreateVoucher(w http.ResponseWriter, r *http.Request) {
	var body adminVoucherBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	voucher, err := s.deps.Admin.CreateVoucher(r.Context(), adminActor(r), body.input())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toVoucherDTO(*voucher))
}

// adminUpdateVoucher mengubah voucher yang sudah ada.
func (s *server) adminUpdateVoucher(w http.ResponseWriter, r *http.Request) {
	var body adminVoucherBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	voucher, err := s.deps.Admin.UpdateVoucher(
		r.Context(), adminActor(r), chi.URLParam(r, "voucherId"), body.input(),
	)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toVoucherDTO(*voucher))
}

// adminDeleteVoucher menghapus voucher.
func (s *server) adminDeleteVoucher(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Admin.DeleteVoucher(
		r.Context(), adminActor(r), chi.URLParam(r, "voucherId"),
	); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
