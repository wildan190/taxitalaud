package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
)

// driverMe mengembalikan profil driver milik akun yang login.
func (s *server) driverMe(w http.ResponseWriter, r *http.Request) {
	driver, err := s.deps.Drivers.Me(r.Context(), authUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toDriverDTO(driver))
}

type driverStatusBody struct {
	Status string   `json:"status"`
	Lat    *float64 `json:"lat"`
	Lng    *float64 `json:"lng"`
}

// driverStatus mengubah status online/offline driver.
func (s *server) driverStatus(w http.ResponseWriter, r *http.Request) {
	var body driverStatusBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}

	var online bool
	switch strings.ToUpper(strings.TrimSpace(body.Status)) {
	case "ONLINE":
		online = true
	case "OFFLINE":
		online = false
	default:
		httpx.Error(w, r, domain.ErrValidation("status harus ONLINE atau OFFLINE"))
		return
	}

	var point *domain.GeoPoint
	if body.Lat != nil && body.Lng != nil {
		point = &domain.GeoPoint{Lat: *body.Lat, Lng: *body.Lng}
	}

	driver, err := s.deps.Drivers.SetStatus(r.Context(), authUser(r).ID, online, point)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toDriverDTO(driver))
}

type driverLocationBody struct {
	Lat      float64  `json:"lat"`
	Lng      float64  `json:"lng"`
	Heading  *float64 `json:"heading"`
	SpeedKMH *float64 `json:"speed_kmh"`
}

// driverLocation menyimpan posisi driver (heartbeat).
func (s *server) driverLocation(w http.ResponseWriter, r *http.Request) {
	var body driverLocationBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	result, err := s.deps.Drivers.UpdateLocation(
		r.Context(),
		authUser(r).ID,
		domain.GeoPoint{Lat: body.Lat, Lng: body.Lng},
	)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, driverLocationDTO{
		Accepted:            result.Accepted,
		HeartbeatTTLSeconds: result.HeartbeatTTLSeconds,
		UpdatedAt:           result.UpdatedAt,
	})
}

// driverOffers mengembalikan tawaran order aktif milik driver.
func (s *server) driverOffers(w http.ResponseWriter, r *http.Request) {
	offers, err := s.deps.Drivers.Offers(r.Context(), authUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if offers == nil {
		offers = []domain.Offer{}
	}
	httpx.JSON(w, r, http.StatusOK, offerListDTO{Items: offers})
}

// driverAccept mengambil tawaran order secara atomik.
func (s *server) driverAccept(w http.ResponseWriter, r *http.Request) {
	trip, err := s.deps.Drivers.Accept(r.Context(), chi.URLParam(r, "tripId"), authUser(r).ID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripResponse{Trip: toTripDTO(trip)})
}

// driverReject menolak tawaran order.
func (s *server) driverReject(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Drivers.Decline(r.Context(), chi.URLParam(r, "tripId"), authUser(r).ID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// driverTripHistory mengembalikan riwayat perjalanan yang pernah ditangani driver.
func (s *server) driverTripHistory(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 100)
	offset := queryInt(r, "offset", 0, 0)

	items, total, err := s.deps.Trips.DriverHistory(r.Context(), authUser(r).ID, limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripPageDTO{
		Items: toTripDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}

// driverEarnings merekap pendapatan harian driver.
func (s *server) driverEarnings(w http.ResponseWriter, r *http.Request) {
	day := time.Now()
	if raw := queryString(r, "date"); raw != "" {
		parsed, err := time.Parse("2006-01-02", raw)
		if err != nil {
			httpx.Error(w, r, domain.ErrValidation("format tanggal harus YYYY-MM-DD"))
			return
		}
		day = parsed
	}
	earnings, err := s.deps.Drivers.Earnings(r.Context(), authUser(r).ID, day)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toEarningsDTO(earnings))
}
