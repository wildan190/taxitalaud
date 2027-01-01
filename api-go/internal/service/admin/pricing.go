package admin

import (
	"context"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Pricing mengambil seluruh konfigurasi tarif.
func (s *Service) Pricing(ctx context.Context) ([]domain.Pricing, error) {
	return s.pricing.List(ctx, false)
}

// UpdatePricing menyimpan konfigurasi tarif satu jenis layanan.
func (s *Service) UpdatePricing(ctx context.Context, actor Actor, pricing *domain.Pricing) (*domain.Pricing, error) {
	if err := pricing.Validate(); err != nil {
		return nil, err
	}
	pricing.UpdatedBy = actor.ID
	if err := s.pricing.Upsert(ctx, pricing); err != nil {
		return nil, err
	}
	updated, err := s.pricing.ByVehicleType(ctx, pricing.VehicleType)
	if err != nil {
		return nil, err
	}
	s.record(ctx, actor, "pricing.update", "pricing", updated.ID, nil, map[string]any{
		"vehicle_type": string(updated.VehicleType),
		"base_fare":    updated.BaseFare,
		"per_km":       updated.PerKM,
		"minimum_fare": updated.MinimumFare,
	})
	return updated, nil
}
