package admin

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Vouchers mengambil daftar voucher dengan paginasi beserta total keseluruhan.
func (s *Service) Vouchers(ctx context.Context, limit, offset int) ([]domain.Voucher, int, error) {
	return s.vouchers.List(ctx, limit, offset)
}

// CreateVoucher membuat voucher baru. Hanya admin yang dapat memanggil operasi ini.
func (s *Service) CreateVoucher(ctx context.Context, actor Actor, in VoucherInput) (*domain.Voucher, error) {
	voucher, err := voucherFromInput(in)
	if err != nil {
		return nil, err
	}
	voucher.ID = uuid.NewString()
	voucher.CreatedBy = actor.ID
	if err := s.vouchers.Create(ctx, voucher); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "voucher.create", "voucher", voucher.ID, nil, voucherSnapshot(voucher))
	return voucher, nil
}

// UpdateVoucher mengubah voucher yang sudah ada.
func (s *Service) UpdateVoucher(ctx context.Context, actor Actor, voucherID string, in VoucherInput) (*domain.Voucher, error) {
	voucher, err := voucherFromInput(in)
	if err != nil {
		return nil, err
	}
	voucher.ID = voucherID
	if err := s.vouchers.Update(ctx, voucher); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "voucher.update", "voucher", voucher.ID, nil, voucherSnapshot(voucher))
	return voucher, nil
}

// DeleteVoucher menghapus voucher.
func (s *Service) DeleteVoucher(ctx context.Context, actor Actor, voucherID string) error {
	if err := s.vouchers.Delete(ctx, voucherID); err != nil {
		return err
	}
	s.record(ctx, actor, "voucher.delete", "voucher", voucherID, nil, nil)
	return nil
}

// voucherSnapshot merangkum voucher untuk catatan audit.
func voucherSnapshot(v *domain.Voucher) map[string]any {
	return map[string]any{
		"code":           v.Code,
		"discount_type":  string(v.DiscountType),
		"discount_value": v.DiscountValue,
		"active":         v.Active,
	}
}

// voucherFromInput memvalidasi payload admin menjadi entitas voucher.
func voucherFromInput(in VoucherInput) (*domain.Voucher, error) {
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if len(code) < 3 {
		return nil, domain.ErrValidation("kode voucher minimal 3 karakter")
	}
	discountType, err := domain.ParseDiscountType(in.DiscountType)
	if err != nil {
		return nil, err
	}
	if in.DiscountValue <= 0 {
		return nil, domain.ErrValidation("nilai diskon harus lebih besar dari nol")
	}
	if discountType == domain.DiscountPercent && in.DiscountValue > 100 {
		return nil, domain.ErrValidation("diskon persen tidak boleh lebih dari 100")
	}
	if in.MaxDiscount < 0 {
		return nil, domain.ErrValidation("batas potongan tidak boleh negatif")
	}
	if in.MinFare < 0 {
		return nil, domain.ErrValidation("tarif minimum tidak boleh negatif")
	}
	if in.Quota < 0 {
		return nil, domain.ErrValidation("kuota tidak boleh negatif")
	}
	if in.StartsAt != nil && in.EndsAt != nil && in.EndsAt.Before(*in.StartsAt) {
		return nil, domain.ErrValidation("masa berakhir harus setelah masa mulai")
	}

	active := true
	if in.Active != nil {
		active = *in.Active
	}

	return &domain.Voucher{
		Code:          code,
		Description:   strings.TrimSpace(in.Description),
		DiscountType:  discountType,
		DiscountValue: in.DiscountValue,
		MaxDiscount:   in.MaxDiscount,
		MinFare:       in.MinFare,
		Quota:         in.Quota,
		StartsAt:      in.StartsAt,
		EndsAt:        in.EndsAt,
		Active:        active,
	}, nil
}
