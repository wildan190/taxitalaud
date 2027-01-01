package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// adminMonitoring mengembalikan titik trip aktif untuk peta monitoring.
func (s *server) adminMonitoring(w http.ResponseWriter, r *http.Request) {
	items, err := s.deps.Admin.Monitoring(r.Context(), queryString(r, "island"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if items == nil {
		items = []domain.ActiveTripPoint{}
	}
	if limit := queryInt(r, "limit", 50, 200); limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	httpx.JSON(w, r, http.StatusOK, activeTripListDTO{Items: items})
}

// adminTrips mengembalikan daftar trip dengan saringan lengkap.
func (s *server) adminTrips(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 50, 200)
	offset := queryInt(r, "offset", 0, 0)

	filter := domain.TripFilter{
		DriverID: queryString(r, "driver_id"),
		Island:   queryString(r, "island"),
		Limit:    limit,
		Offset:   offset,
	}
	if raw := upperOrEmpty(r, "status"); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			status := domain.TripStatus(strings.TrimSpace(item))
			if status.Valid() {
				filter.Status = append(filter.Status, status)
			}
		}
	}
	if raw := upperOrEmpty(r, "vehicle_type"); raw != "" {
		vehicle, err := domain.ParseVehicleType(raw)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		filter.VehicleType = &vehicle
	}
	if raw := queryString(r, "from"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			httpx.Error(w, r, domain.ErrValidation("format from harus RFC3339"))
			return
		}
		filter.From = &parsed
	}
	if raw := queryString(r, "to"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			httpx.Error(w, r, domain.ErrValidation("format to harus RFC3339"))
			return
		}
		filter.To = &parsed
	}

	items, total, err := s.deps.Admin.Trips(r.Context(), filter)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripPageDTO{
		Items: toTripDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}
