package httpapi

import (
	"net/http"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// adminPricing mengembalikan seluruh konfigurasi tarif.
func (s *server) adminPricing(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Admin.Pricing(r.Context())
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, pricingListDTO{Items: toPricingDTOs(items)})
}

type adminPricingBody struct {
	VehicleType     string  `json:"vehicle_type"`
	BaseFare        int64   `json:"base_fare"`
	PerKM           int64   `json:"per_km"`
	PerMinute       int64   `json:"per_minute"`
	MinimumFare     int64   `json:"minimum_fare"`
	SurgeMultiplier float64 `json:"surge_multiplier"`
	CancelFee       int64   `json:"cancel_fee"`
	Active          *bool   `json:"active"`
}

// adminUpdatePricing menyimpan konfigurasi tarif satu jenis layanan.
func (s *server) adminUpdatePricing(w http.ResponseWriter, r *http.Request) {
	var body adminPricingBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	vehicle, err := domain.ParseVehicleType(body.VehicleType)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}

	surge := body.SurgeMultiplier
	if surge == 0 {
		surge = 1
	}
	active := true
	if body.Active != nil {
		active = *body.Active
	}

	updated, err := s.deps.Admin.UpdatePricing(r.Context(), adminActor(r), &domain.Pricing{
		VehicleType:     vehicle,
		BaseFare:        body.BaseFare,
		PerKM:           body.PerKM,
		PerMinute:       body.PerMinute,
		MinimumFare:     body.MinimumFare,
		SurgeMultiplier: surge,
		CancelFee:       body.CancelFee,
		Active:          active,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toPricingDTO(*updated))
}
