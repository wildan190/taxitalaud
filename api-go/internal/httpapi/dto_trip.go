package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ---------------------------------------------------------------------------
// Trip
// ---------------------------------------------------------------------------

type tripDTO struct {
	ID             string             `json:"id"`
	Status         domain.TripStatus  `json:"status"`
	VehicleType    domain.VehicleType `json:"vehicle_type"`
	PassengerID    string             `json:"passenger_id"`
	PassengerName  string             `json:"passenger_name"`
	DriverID       *string            `json:"driver_id"`
	DriverName     string             `json:"driver_name,omitempty"`
	DriverPhone    string             `json:"driver_phone,omitempty"`
	DriverPlate    string             `json:"driver_plate,omitempty"`
	DriverPoint    *domain.GeoPoint   `json:"driver_point,omitempty"`
	Pickup         domain.GeoPoint    `json:"pickup"`
	PickupAddress  string             `json:"pickup_address,omitempty"`
	Dropoff        domain.GeoPoint    `json:"dropoff"`
	DropoffAddress string             `json:"dropoff_address,omitempty"`
	DistanceKM     float64            `json:"distance_km"`
	DurationMin    float64            `json:"duration_min"`
	FareIDR        int64              `json:"fare_idr"`
	VoucherCode    string             `json:"voucher_code,omitempty"`
	DiscountIDR    int64              `json:"discount_idr"`
	// Detail layanan: keterangan barang (GoKirim) dan jenis perahu (Charter Laut).
	CargoDescription    string `json:"cargo_description,omitempty"`
	CargoRecipientName  string `json:"cargo_recipient_name,omitempty"`
	CargoRecipientPhone string `json:"cargo_recipient_phone,omitempty"`
	BoatType            string `json:"boat_type,omitempty"`
	// Poin bonus: diperoleh saat selesai, dipakai saat memesan.
	PointsEarned      int64 `json:"points_earned"`
	PointsRedeemed    int64 `json:"points_redeemed"`
	PointsDiscountIDR int64 `json:"points_discount_idr"`
	// DriverFareIDR adalah tarif penuh untuk driver (tidak dikurangi poin).
	DriverFareIDR int64                `json:"driver_fare_idr"`
	Quote         domain.Quote         `json:"quote"`
	PaymentMethod domain.PaymentMethod `json:"payment_method"`
	PaymentStatus domain.PaymentStatus `json:"payment_status"`
	// Detail kanal pembayaran Midtrans Core API (VA/bill/QR) agar penumpang
	// dapat menyelesaikan pembayaran tanpa membuka peramban.
	PaymentChannel    string     `json:"payment_channel,omitempty"`
	PaymentNumber     string     `json:"payment_number,omitempty"`
	PaymentBillerCode string     `json:"payment_biller_code,omitempty"`
	PaymentQRURL      string     `json:"payment_qr_url,omitempty"`
	PaymentExpiresAt  *time.Time `json:"payment_expires_at,omitempty"`
	Rating            *int       `json:"rating,omitempty"`
	RatingComment     string     `json:"rating_comment,omitempty"`
	CancelReason      string     `json:"cancel_reason,omitempty"`
	RequestedAt       time.Time  `json:"requested_at"`
	AssignedAt        *time.Time `json:"assigned_at"`
	ArrivingAt        *time.Time `json:"arriving_at"`
	StartedAt         *time.Time `json:"started_at"`
	CompletedAt       *time.Time `json:"completed_at"`
	CancelledAt       *time.Time `json:"cancelled_at"`
}

type tripResponse struct {
	Trip           tripDTO `json:"trip"`
	OfferedDrivers int     `json:"offered_drivers"`
}

type tripPageDTO struct {
	Items  []tripDTO `json:"items"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

type estimateResponse struct {
	Quote           domain.Quote           `json:"quote"`
	Options         []domain.Quote         `json:"options"`
	PaymentMethods  []domain.PaymentMethod `json:"payment_methods"`
	AverageSpeedKMH float64                `json:"average_speed_kmh"`
	// RouteGeometry adalah geometri rute dalam format [lat, lng]. Kosong bila
	// perutean tidak tersedia atau gagal.
	RouteGeometry [][2]float64 `json:"route_geometry"`
}

// tripRouteResponse adalah hasil perutean sebuah trip.
type tripRouteResponse struct {
	DistanceKM  float64      `json:"distance_km"`
	DurationMin float64      `json:"duration_min"`
	Geometry    [][2]float64 `json:"geometry"`
}

func toTripDTO(trip *domain.Trip) tripDTO {
	dto := tripDTO{
		ID:                  trip.ID,
		Status:              trip.Status,
		VehicleType:         trip.VehicleType,
		PassengerID:         trip.PassengerID,
		PassengerName:       trip.PassengerName,
		DriverName:          trip.DriverName,
		DriverPhone:         trip.DriverPhone,
		DriverPlate:         trip.DriverPlate,
		Pickup:              trip.Pickup,
		PickupAddress:       trip.PickupAddress,
		Dropoff:             trip.Dropoff,
		DropoffAddress:      trip.DropoffAddress,
		DistanceKM:          trip.DistanceKM,
		DurationMin:         trip.DurationMin,
		FareIDR:             trip.FareIDR,
		VoucherCode:         trip.VoucherCode,
		DiscountIDR:         trip.DiscountIDR,
		CargoDescription:    trip.CargoDescription,
		CargoRecipientName:  trip.CargoRecipientName,
		CargoRecipientPhone: trip.CargoRecipientPhone,
		BoatType:            trip.BoatType,
		PointsEarned:        trip.PointsEarned,
		PointsRedeemed:      trip.PointsRedeemed,
		PointsDiscountIDR:   trip.PointsDiscountIDR,
		DriverFareIDR:       trip.DriverFareIDR,
		Quote:               trip.Quote,
		PaymentMethod:       trip.PaymentMethod,
		PaymentStatus:       trip.PaymentStatus,
		PaymentChannel:      trip.PaymentChannel,
		PaymentNumber:       trip.PaymentNumber,
		PaymentBillerCode:   trip.PaymentBillerCode,
		PaymentQRURL:        trip.PaymentQRURL,
		PaymentExpiresAt:    trip.PaymentExpiresAt,
		Rating:              trip.RatingScore,
		RatingComment:       trip.RatingComment,
		CancelReason:        trip.CancelReason,
		RequestedAt:         trip.RequestedAt,
		AssignedAt:          trip.AssignedAt,
		ArrivingAt:          trip.ArrivingAt,
		StartedAt:           trip.StartedAt,
		CompletedAt:         trip.CompletedAt,
		CancelledAt:         trip.CancelledAt,
	}
	if trip.DriverID != "" {
		driverID := trip.DriverID
		dto.DriverID = &driverID
	}
	return dto
}

func toTripDTOs(items []domain.Trip) []tripDTO {
	out := make([]tripDTO, 0, len(items))
	for index := range items {
		out = append(out, toTripDTO(&items[index]))
	}
	return out
}

// ratingResponse adalah hasil penilaian penumpang beserta agregat driver.
type ratingResponse struct {
	TripID        string    `json:"trip_id"`
	Score         int       `json:"score"`
	Comment       string    `json:"comment,omitempty"`
	DriverID      string    `json:"driver_id"`
	DriverRating  float64   `json:"driver_rating"`
	DriverRatings int       `json:"driver_rating_count"`
	CreatedAt     time.Time `json:"created_at"`
}

func toRatingResponse(rating *domain.TripRating, aggregate *domain.DriverRating) ratingResponse {
	return ratingResponse{
		TripID:        rating.TripID,
		Score:         rating.Score,
		Comment:       rating.Comment,
		DriverID:      rating.DriverID,
		DriverRating:  aggregate.Rating,
		DriverRatings: aggregate.Count,
		CreatedAt:     rating.CreatedAt,
	}
}
