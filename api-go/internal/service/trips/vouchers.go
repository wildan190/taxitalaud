package trips

import (
	"context"
	"strings"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// resolveVoucher mengambil dan memvalidasi voucher berdasarkan kode untuk sebuah
// tarif. Mengembalikan (nil, 0, nil) bila kode kosong, sehingga pemakaian
// voucher bersifat opsional.
func (s *Service) resolveVoucher(ctx context.Context, code string, fareIDR int64) (*domain.Voucher, int64, error) {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	if normalized == "" {
		return nil, 0, nil
	}
	voucher, err := s.vouchers.ByCode(ctx, normalized)
	if err != nil {
		if domain.AsAPIError(err).Code == domain.CodeNotFound {
			return nil, 0, domain.ErrValidation("kode voucher tidak ditemukan")
		}
		return nil, 0, err
	}
	if err := voucher.UsableAt(s.clock.Now()); err != nil {
		return nil, 0, err
	}
	if voucher.MinFare > 0 && fareIDR < voucher.MinFare {
		return nil, 0, domain.ErrValidation("tarif belum mencapai minimum untuk memakai voucher ini")
	}
	discount := voucher.DiscountFor(fareIDR)
	if discount <= 0 {
		return nil, 0, domain.ErrValidation("voucher tidak memberi potongan untuk tarif ini")
	}
	return voucher, discount, nil
}

// PreviewVoucher memeriksa kode voucher untuk sebuah tarif tanpa membuat pesanan.
// Dipakai penumpang untuk melihat potongan sebelum memesan.
func (s *Service) PreviewVoucher(ctx context.Context, code string, fareIDR int64) (VoucherPreview, error) {
	if fareIDR <= 0 {
		return VoucherPreview{}, domain.ErrValidation("tarif tidak valid")
	}
	voucher, discount, err := s.resolveVoucher(ctx, code, fareIDR)
	if err != nil {
		return VoucherPreview{}, err
	}
	if voucher == nil {
		return VoucherPreview{}, domain.ErrValidation("kode voucher wajib diisi")
	}
	return VoucherPreview{
		Code:          voucher.Code,
		Description:   voucher.Description,
		DiscountType:  voucher.DiscountType,
		DiscountValue: voucher.DiscountValue,
		DiscountIDR:   discount,
		TotalIDR:      fareIDR - discount,
	}, nil
}
