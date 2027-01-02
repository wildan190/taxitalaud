package httpapi

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/platform/httpx"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/trips"
)

type estimateRequestBody struct {
	Pickup      domain.GeoPoint `json:"pickup"`
	Dropoff     domain.GeoPoint `json:"dropoff"`
	VehicleType string          `json:"vehicle_type"`
}

// estimateTrip menghitung estimasi jarak, durasi, dan tarif.
func (s *server) estimateTrip(w http.ResponseWriter, r *http.Request) {
	var body estimateRequestBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	vehicle, err := domain.ParseVehicleType(body.VehicleType)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	result, err := s.deps.Trips.Estimate(r.Context(), body.Pickup, body.Dropoff, vehicle)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, estimateResponse{
		Quote:           result.Quote,
		Options:         result.Options,
		PaymentMethods:  result.PaymentMethods,
		AverageSpeedKMH: result.AverageSpeedKMH,
		RouteGeometry:   geometryPairs(result.Geometry),
	})
}

type createTripBody struct {
	Pickup         domain.GeoPoint `json:"pickup"`
	Dropoff        domain.GeoPoint `json:"dropoff"`
	PickupAddress  string          `json:"pickup_address"`
	DropoffAddress string          `json:"dropoff_address"`
	VehicleType    string          `json:"vehicle_type"`
	PaymentMethod  string          `json:"payment_method"`
	VoucherCode    string          `json:"voucher_code"`
	// Detail layanan: keterangan barang untuk GoKirim dan jenis perahu untuk
	// Charter Laut.
	CargoDescription    string `json:"cargo_description"`
	CargoRecipientName  string `json:"cargo_recipient_name"`
	CargoRecipientPhone string `json:"cargo_recipient_phone"`
	BoatType            string `json:"boat_type"`
	// UsePoints: penumpang memilih memakai poin bonus untuk memotong harga.
	UsePoints bool `json:"use_points"`
}

// createTrip membuat pesanan perjalanan baru lalu menawarkannya ke driver.
func (s *server) createTrip(w http.ResponseWriter, r *http.Request) {
	var body createTripBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	vehicle, err := domain.ParseVehicleType(body.VehicleType)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	// Metode pembayaran boleh dikosongkan; service akan memakai metode aktif
	// pertama yang tersedia.
	var paymentMethod domain.PaymentMethod
	if strings.TrimSpace(body.PaymentMethod) != "" {
		paymentMethod, err = domain.ParsePaymentMethod(body.PaymentMethod)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
	}
	trip, offered, err := s.deps.Trips.Create(r.Context(), authUser(r).ID, trips.CreateInput{
		Pickup:              body.Pickup,
		Dropoff:             body.Dropoff,
		PickupAddress:       body.PickupAddress,
		DropoffAddress:      body.DropoffAddress,
		VehicleType:         vehicle,
		PaymentMethod:       paymentMethod,
		VoucherCode:         body.VoucherCode,
		CargoDescription:    body.CargoDescription,
		CargoRecipientName:  body.CargoRecipientName,
		CargoRecipientPhone: body.CargoRecipientPhone,
		BoatType:            body.BoatType,
		UsePoints:           body.UsePoints,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, tripResponse{Trip: toTripDTO(trip), OfferedDrivers: offered})
}

type voucherPreviewBody struct {
	Code    string `json:"code"`
	FareIDR int64  `json:"fare_idr"`
}

// previewVoucher memeriksa kode voucher untuk sebuah tarif tanpa membuat pesanan.
func (s *server) previewVoucher(w http.ResponseWriter, r *http.Request) {
	var body voucherPreviewBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	preview, err := s.deps.Trips.PreviewVoucher(r.Context(), body.Code, body.FareIDR)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, voucherPreviewDTO{
		Code:          preview.Code,
		Description:   preview.Description,
		DiscountType:  preview.DiscountType,
		DiscountValue: preview.DiscountValue,
		DiscountIDR:   preview.DiscountIDR,
		TotalIDR:      preview.TotalIDR,
	})
}

// tripHistory mengembalikan riwayat perjalanan pemanggil.
func (s *server) tripHistory(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 100)
	offset := queryInt(r, "offset", 0, 0)

	items, total, err := s.deps.Trips.History(r.Context(), authUser(r).ID, limit, offset)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripPageDTO{
		Items: toTripDTOs(items), Total: total, Limit: limit, Offset: offset,
	})
}

// getTrip mengembalikan detail satu trip.
func (s *server) getTrip(w http.ResponseWriter, r *http.Request) {
	user := authUser(r)
	trip, err := s.deps.Trips.ByID(r.Context(), chi.URLParam(r, "tripId"), trips.Actor{ID: user.ID, Role: user.ActiveRole})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripResponse{Trip: toTripDTO(trip)})
}

// tripRoute mengembalikan rute perjalanan (jarak, durasi, geometri) sebuah trip.
func (s *server) tripRoute(w http.ResponseWriter, r *http.Request) {
	user := authUser(r)
	metrics, err := s.deps.Trips.TripRoute(
		r.Context(),
		chi.URLParam(r, "tripId"),
		trips.Actor{ID: user.ID, Role: user.ActiveRole},
	)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripRouteResponse{
		DistanceKM:  metrics.DistanceKM,
		DurationMin: metrics.DurationMin,
		Geometry:    geometryPairs(metrics.Geometry),
	})
}

type cancelTripBody struct {
	Reason string `json:"reason"`
}

// cancelTrip membatalkan trip yang masih aktif.
func (s *server) cancelTrip(w http.ResponseWriter, r *http.Request) {
	var body cancelTripBody
	if err := decodeOptional(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	user := authUser(r)
	trip, err := s.deps.Trips.Cancel(
		r.Context(),
		chi.URLParam(r, "tripId"),
		trips.Actor{ID: user.ID, Role: user.ActiveRole},
		body.Reason,
	)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripResponse{Trip: toTripDTO(trip)})
}

type updateTripStatusBody struct {
	Status string   `json:"status"`
	Lat    *float64 `json:"lat"`
	Lng    *float64 `json:"lng"`
}

// updateTripStatus memajukan status trip oleh driver yang ditugaskan.
func (s *server) updateTripStatus(w http.ResponseWriter, r *http.Request) {
	var body updateTripStatusBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	status, err := domain.ParseTripStatus(body.Status)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	trip, err := s.deps.Trips.UpdateStatus(r.Context(), chi.URLParam(r, "tripId"), authUser(r).ID, status, "")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, tripResponse{Trip: toTripDTO(trip)})
}

type rateTripBody struct {
	Score   int    `json:"score"`
	Comment string `json:"comment"`
}

// rateTrip mencatat penilaian penumpang atas perjalanan yang sudah selesai.
func (s *server) rateTrip(w http.ResponseWriter, r *http.Request) {
	var body rateTripBody
	if err := httpx.Decode(r, &body); err != nil {
		httpx.Error(w, r, err)
		return
	}
	user := authUser(r)
	rating, aggregate, err := s.deps.Trips.Rate(
		r.Context(),
		chi.URLParam(r, "tripId"),
		trips.Actor{ID: user.ID, Role: user.ActiveRole},
		body.Score,
		body.Comment,
	)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, r, http.StatusCreated, toRatingResponse(rating, aggregate))
}
