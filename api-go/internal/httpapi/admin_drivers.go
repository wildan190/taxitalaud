package httpapi

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// parseDriverStatuses menyaring status driver yang dikenal dari daftar string.
func parseDriverStatuses(raw []string) []domain.DriverStatus {
	out := make([]domain.DriverStatus, 0, len(raw))
	for _, item := range raw {
		status := domain.DriverStatus(strings.ToUpper(item))
		if status.Valid() {
			out = append(out, status)
		}
	}
	return out
}

// adminDrivers mengembalikan daftar driver untuk verifikasi.
func (s *server) adminDrivers(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 100)
	offset := queryInt(r, "offset", 0, 0)

	filter := domain.DriverFilter{
		Status:     parseDriverStatuses(queryList(r, "status")),
		Query:      queryString(r, "q"),
		OnlineOnly: queryBool(r, "online_only"),
		Limit:      limit,
		Offset:     offset,
	}
	if raw := upperOrEmpty(r, "vehicle_type"); raw != "" {
		vehicle, err := domain.ParseVehicleType(raw)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		filter.VehicleType = &vehicle
	}

	items, total, summary, err := s.deps.Admin.Drivers(r.Context(), filter)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, driverPageDTO{
		Items: toDriverDTOs(items), Total: total, Limit: limit, Offset: offset, Summary: summary,
	})
}

// adminDriverDetail mengembalikan detail driver beserta dokumen verifikasi.
func (s *server) adminDriverDetail(w http.ResponseWriter, r *http.Request) {
	driver, documents, err := s.deps.Admin.DriverDetail(r.Context(), chi.URLParam(r, "driverId"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, driverDetailDTO{
		Driver:    toDriverDTO(driver),
		Documents: toDriverDocumentDTOs(documents),
	})
}

type adminVerifyDriverBody struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

// adminVerifyDriver mengubah status verifikasi driver.
func (s *server) adminVerifyDriver(w http.ResponseWriter, r *http.Request) {
	var body adminVerifyDriverBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	status := domain.DriverStatus(strings.ToUpper(strings.TrimSpace(body.Status)))
	if !status.Valid() {
		httpx.Error(w, r, domain.ErrValidation("status driver tidak dikenal"))
		return
	}
	driver, err := s.deps.Admin.VerifyDriver(r.Context(), adminActor(r), chi.URLParam(r, "driverId"), status, body.Note)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toDriverDTO(driver))
}
