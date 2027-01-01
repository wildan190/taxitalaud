// Package httpapi menyusun lapisan HTTP Taxi Talaud: DTO respons, handler,
// dan router chi. Bentuk respons dijaga agar sesuai docs/openapi.yaml.
package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/jetamp/taxi-talaud/api-go/internal/service/auth"
)

// ---------------------------------------------------------------------------
// Kesehatan
// ---------------------------------------------------------------------------

type healthResponse struct {
	Status  string    `json:"status"`
	App     string    `json:"app"`
	Version string    `json:"version"`
	Env     string    `json:"env"`
	Time    time.Time `json:"time"`
}

type readyChecks struct {
	Postgres string `json:"postgres"`
	Redis    string `json:"redis"`
}

type readyResponse struct {
	Status               string      `json:"status"`
	Checks               readyChecks `json:"checks"`
	WebsocketConnections int         `json:"websocket_connections"`
	Time                 time.Time   `json:"time"`
}

// ---------------------------------------------------------------------------
// Autentikasi
// ---------------------------------------------------------------------------

type tokenPairDTO struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	TokenType        string    `json:"token_type"`
	ExpiresIn        int       `json:"expires_in"`
	ExpiresAt        time.Time `json:"expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
}

type authSessionDTO struct {
	User         domain.AuthUser `json:"user"`
	Tokens       tokenPairDTO    `json:"tokens"`
	DriverStatus *string         `json:"driver_status,omitempty"`
}

type meResponse struct {
	User   domain.AuthUser   `json:"user"`
	Email  string            `json:"email,omitempty"`
	Phone  string            `json:"phone,omitempty"`
	Status domain.UserStatus `json:"status"`
	Driver *driverDTO        `json:"driver,omitempty"`
}

func toAuthSession(session auth.Session, accessTTL time.Duration) authSessionDTO {
	dto := authSessionDTO{
		User: session.User,
		Tokens: tokenPairDTO{
			AccessToken:      session.Tokens.AccessToken,
			RefreshToken:     session.Tokens.RefreshToken,
			TokenType:        "Bearer",
			ExpiresIn:        int(accessTTL.Seconds()),
			ExpiresAt:        session.Tokens.AccessExpiresAt,
			RefreshExpiresAt: session.Tokens.RefreshExpiresAt,
		},
	}
	if session.DriverStatus != nil {
		status := string(*session.DriverStatus)
		dto.DriverStatus = &status
	}
	return dto
}

// ---------------------------------------------------------------------------
// Geofence
// ---------------------------------------------------------------------------

type bboxDTO struct {
	MinLat float64 `json:"min_lat"`
	MinLng float64 `json:"min_lng"`
	MaxLat float64 `json:"max_lat"`
	MaxLng float64 `json:"max_lng"`
}

type geofenceDTO struct {
	Name      string         `json:"name"`
	BBox      bboxDTO        `json:"bbox"`
	Polygons  [][][2]float64 `json:"polygons"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func toGeofenceDTO(g *domain.Geofence) geofenceDTO {
	polygons := make([][][2]float64, 0, len(g.Polygons))
	for _, polygon := range g.Polygons {
		ring := make([][2]float64, 0, len(polygon))
		for _, point := range polygon {
			ring = append(ring, [2]float64{point.Lat, point.Lng})
		}
		polygons = append(polygons, ring)
	}
	return geofenceDTO{
		Name: g.Name,
		BBox: bboxDTO{
			MinLat: g.BBox.MinLat,
			MinLng: g.BBox.MinLng,
			MaxLat: g.BBox.MaxLat,
			MaxLng: g.BBox.MaxLng,
		},
		Polygons:  polygons,
		UpdatedAt: g.UpdatedAt,
	}
}

// ---------------------------------------------------------------------------
// POI & pengumuman
// ---------------------------------------------------------------------------

type poiDTO struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	Category domain.POICategory `json:"category"`
	Island   string             `json:"island"`
	Address  string             `json:"address"`
	Lat      float64            `json:"lat"`
	Lng      float64            `json:"lng"`
}

type poiListDTO struct {
	Items   []poiDTO `json:"items"`
	Islands []string `json:"islands"`
}

// poiPageDTO adalah respons daftar POI admin yang terpaginasi.
type poiPageDTO struct {
	Items  []poiDTO `json:"items"`
	Total  int      `json:"total"`
	Limit  int      `json:"limit"`
	Offset int      `json:"offset"`
}

func toPOIDTO(poi domain.POI) poiDTO {
	return poiDTO{
		ID: poi.ID, Name: poi.Name, Category: poi.Category, Island: poi.Island,
		Address: poi.Address, Lat: poi.Point.Lat, Lng: poi.Point.Lng,
	}
}

func toPOIDTOs(items []domain.POI) []poiDTO {
	out := make([]poiDTO, 0, len(items))
	for _, poi := range items {
		out = append(out, toPOIDTO(poi))
	}
	return out
}

type announcementDTO struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	Audience    string    `json:"audience"`
	Severity    string    `json:"severity"`
	Active      bool      `json:"active"`
	PublishedAt time.Time `json:"published_at"`
}

type announcementListDTO struct {
	Items []announcementDTO `json:"items"`
}

func toAnnouncementDTOs(items []domain.Announcement) []announcementDTO {
	out := make([]announcementDTO, 0, len(items))
	for _, item := range items {
		out = append(out, toAnnouncementDTO(item))
	}
	return out
}

func toAnnouncementDTO(item domain.Announcement) announcementDTO {
	return announcementDTO{
		ID: item.ID, Title: item.Title, Body: item.Body, Audience: item.Audience,
		Severity: item.Severity, Active: item.Active, PublishedAt: item.PublishedAt,
	}
}

// ---------------------------------------------------------------------------
// Trip
// ---------------------------------------------------------------------------

type tripDTO struct {
	ID             string               `json:"id"`
	Status         domain.TripStatus    `json:"status"`
	VehicleType    domain.VehicleType   `json:"vehicle_type"`
	PassengerID    string               `json:"passenger_id"`
	PassengerName  string               `json:"passenger_name"`
	DriverID       *string              `json:"driver_id"`
	DriverName     string               `json:"driver_name,omitempty"`
	DriverPhone    string               `json:"driver_phone,omitempty"`
	DriverPlate    string               `json:"driver_plate,omitempty"`
	DriverPoint    *domain.GeoPoint     `json:"driver_point,omitempty"`
	Pickup         domain.GeoPoint      `json:"pickup"`
	PickupAddress  string               `json:"pickup_address,omitempty"`
	Dropoff        domain.GeoPoint      `json:"dropoff"`
	DropoffAddress string               `json:"dropoff_address,omitempty"`
	DistanceKM     float64              `json:"distance_km"`
	DurationMin    float64              `json:"duration_min"`
	FareIDR        int64                `json:"fare_idr"`
	Quote          domain.Quote         `json:"quote"`
	PaymentMethod  domain.PaymentMethod `json:"payment_method"`
	PaymentStatus  domain.PaymentStatus `json:"payment_status"`
	Rating         *int                 `json:"rating,omitempty"`
	RatingComment  string               `json:"rating_comment,omitempty"`
	CancelReason   string               `json:"cancel_reason,omitempty"`
	RequestedAt    time.Time            `json:"requested_at"`
	AssignedAt     *time.Time           `json:"assigned_at"`
	ArrivingAt     *time.Time           `json:"arriving_at"`
	StartedAt      *time.Time           `json:"started_at"`
	CompletedAt    *time.Time           `json:"completed_at"`
	CancelledAt    *time.Time           `json:"cancelled_at"`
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

// geometryPairs mengubah daftar titik menjadi array [lat, lng] untuk respons JSON.
func geometryPairs(points []domain.GeoPoint) [][2]float64 {
	out := make([][2]float64, 0, len(points))
	for _, point := range points {
		out = append(out, [2]float64{point.Lat, point.Lng})
	}
	return out
}

func toTripDTO(trip *domain.Trip) tripDTO {
	dto := tripDTO{
		ID:             trip.ID,
		Status:         trip.Status,
		VehicleType:    trip.VehicleType,
		PassengerID:    trip.PassengerID,
		PassengerName:  trip.PassengerName,
		DriverName:     trip.DriverName,
		DriverPhone:    trip.DriverPhone,
		DriverPlate:    trip.DriverPlate,
		Pickup:         trip.Pickup,
		PickupAddress:  trip.PickupAddress,
		Dropoff:        trip.Dropoff,
		DropoffAddress: trip.DropoffAddress,
		DistanceKM:     trip.DistanceKM,
		DurationMin:    trip.DurationMin,
		FareIDR:        trip.FareIDR,
		Quote:          trip.Quote,
		PaymentMethod:  trip.PaymentMethod,
		PaymentStatus:  trip.PaymentStatus,
		Rating:         trip.RatingScore,
		RatingComment:  trip.RatingComment,
		CancelReason:   trip.CancelReason,
		RequestedAt:    trip.RequestedAt,
		AssignedAt:     trip.AssignedAt,
		ArrivingAt:     trip.ArrivingAt,
		StartedAt:      trip.StartedAt,
		CompletedAt:    trip.CompletedAt,
		CancelledAt:    trip.CancelledAt,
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

// ---------------------------------------------------------------------------
// Pembayaran
// ---------------------------------------------------------------------------

// paymentIntentResponse adalah hasil pembuatan niat pembayaran Snap.
type paymentIntentResponse struct {
	Provider    string `json:"provider"`
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// ---------------------------------------------------------------------------
// Driver
// ---------------------------------------------------------------------------

type driverDTO struct {
	UserID         string              `json:"user_id"`
	FullName       string              `json:"full_name"`
	Phone          string              `json:"phone,omitempty"`
	LicenseNumber  string              `json:"license_number"`
	VehicleType    domain.VehicleType  `json:"vehicle_type"`
	VehiclePlate   string              `json:"vehicle_plate"`
	VehicleBrand   string              `json:"vehicle_brand,omitempty"`
	VehicleColor   string              `json:"vehicle_color,omitempty"`
	Status         domain.DriverStatus `json:"status"`
	IsOnline       bool                `json:"is_online"`
	Rating         float64             `json:"rating"`
	RatingCount    int                 `json:"rating_count"`
	TotalTrips     int                 `json:"total_trips"`
	LastPoint      *domain.GeoPoint    `json:"last_point,omitempty"`
	LastLocationAt *time.Time          `json:"last_location_at"`
	CreatedAt      time.Time           `json:"created_at"`
}

type driverDocumentDTO struct {
	ID        string              `json:"id"`
	DocType   domain.DocumentType `json:"doc_type"`
	FileURL   string              `json:"file_url"`
	Status    domain.DriverStatus `json:"status"`
	Note      string              `json:"note,omitempty"`
	CreatedAt time.Time           `json:"created_at"`
}

type driverDetailDTO struct {
	Driver    driverDTO           `json:"driver"`
	Documents []driverDocumentDTO `json:"documents"`
}

type driverPageDTO struct {
	Items   []driverDTO          `json:"items"`
	Total   int                  `json:"total"`
	Limit   int                  `json:"limit"`
	Offset  int                  `json:"offset"`
	Summary domain.DriverSummary `json:"summary"`
}

type driverLocationDTO struct {
	Accepted            bool      `json:"accepted"`
	HeartbeatTTLSeconds int       `json:"heartbeat_ttl_seconds"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type offerListDTO struct {
	Items []domain.Offer `json:"items"`
}

func toDriverDTO(driver *domain.Driver) driverDTO {
	return driverDTO{
		UserID:         driver.UserID,
		FullName:       driver.FullName,
		Phone:          driver.Phone,
		LicenseNumber:  driver.LicenseNumber,
		VehicleType:    driver.VehicleType,
		VehiclePlate:   driver.VehiclePlate,
		VehicleBrand:   driver.VehicleBrand,
		VehicleColor:   driver.VehicleColor,
		Status:         driver.Status,
		IsOnline:       driver.IsOnline,
		Rating:         driver.Rating,
		RatingCount:    driver.RatingCount,
		TotalTrips:     driver.TotalTrips,
		LastPoint:      driver.LastPoint,
		LastLocationAt: driver.LastLocationAt,
		CreatedAt:      driver.CreatedAt,
	}
}

func toDriverDTOs(items []domain.Driver) []driverDTO {
	out := make([]driverDTO, 0, len(items))
	for index := range items {
		out = append(out, toDriverDTO(&items[index]))
	}
	return out
}

func toDriverDocumentDTOs(items []domain.DriverDocument) []driverDocumentDTO {
	out := make([]driverDocumentDTO, 0, len(items))
	for _, doc := range items {
		out = append(out, driverDocumentDTO{
			ID: doc.ID, DocType: doc.DocType, FileURL: doc.FileURL,
			Status: doc.Status, Note: doc.Note, CreatedAt: doc.CreatedAt,
		})
	}
	return out
}

// ---------------------------------------------------------------------------
// Admin
// ---------------------------------------------------------------------------

type adminUserDTO struct {
	ID        string            `json:"id"`
	Email     string            `json:"email,omitempty"`
	Phone     string            `json:"phone,omitempty"`
	FullName  string            `json:"full_name"`
	Roles     []domain.Role     `json:"roles"`
	Status    domain.UserStatus `json:"status"`
	Driver    *driverDTO        `json:"driver,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

type pricingDTO struct {
	ID              string             `json:"id"`
	VehicleType     domain.VehicleType `json:"vehicle_type"`
	BaseFare        int64              `json:"base_fare"`
	PerKM           int64              `json:"per_km"`
	PerMinute       int64              `json:"per_minute"`
	MinimumFare     int64              `json:"minimum_fare"`
	SurgeMultiplier float64            `json:"surge_multiplier"`
	CancelFee       int64              `json:"cancel_fee"`
	Active          bool               `json:"active"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

type pricingListDTO struct {
	Items []pricingDTO `json:"items"`
}

// paymentSettingsDTO adalah konfigurasi pembayaran yang diatur admin.
type paymentSettingsDTO struct {
	CashActive         bool                   `json:"cash_active"`
	MidtransActive     bool                   `json:"midtrans_active"`
	MidtransServerKey  string                 `json:"midtrans_server_key"`
	MidtransClientKey  string                 `json:"midtrans_client_key"`
	MidtransMerchantID string                 `json:"midtrans_merchant_id"`
	MidtransMode       domain.MidtransMode    `json:"midtrans_mode"`
	Methods            []domain.PaymentMethod `json:"methods"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

func toPaymentSettingsDTO(settings *domain.PaymentSettings) paymentSettingsDTO {
	return paymentSettingsDTO{
		CashActive:         settings.CashActive,
		MidtransActive:     settings.MidtransActive,
		MidtransServerKey:  settings.MidtransServerKey,
		MidtransClientKey:  settings.MidtransClientKey,
		MidtransMerchantID: settings.MidtransMerchantID,
		MidtransMode:       settings.MidtransMode,
		Methods:            settings.Methods(),
		UpdatedAt:          settings.UpdatedAt,
	}
}

type activeTripListDTO struct {
	Items []domain.ActiveTripPoint `json:"items"`
}

type auditDTO struct {
	ID        int64          `json:"id"`
	ActorID   string         `json:"actor_id"`
	ActorRole string         `json:"actor_role"`
	Action    string         `json:"action"`
	Entity    string         `json:"entity"`
	EntityID  string         `json:"entity_id"`
	Before    map[string]any `json:"before"`
	After     map[string]any `json:"after"`
	IP        string         `json:"ip"`
	CreatedAt time.Time      `json:"created_at"`
}

type auditListDTO struct {
	Items []auditDTO `json:"items"`
	Total int        `json:"total"`
}

type earningsDTO struct {
	Date           string    `json:"date"`
	TotalTrips     int       `json:"total_trips"`
	TotalFareIDR   int64     `json:"total_fare_idr"`
	CompletedTrips int       `json:"completed_trips"`
	CancelledTrips int       `json:"cancelled_trips"`
	Items          []tripDTO `json:"items"`
}

func toPricingDTO(pricing domain.Pricing) pricingDTO {
	return pricingDTO{
		ID: pricing.ID, VehicleType: pricing.VehicleType, BaseFare: pricing.BaseFare,
		PerKM: pricing.PerKM, PerMinute: pricing.PerMinute, MinimumFare: pricing.MinimumFare,
		SurgeMultiplier: pricing.SurgeMultiplier, CancelFee: pricing.CancelFee,
		Active: pricing.Active, UpdatedAt: pricing.UpdatedAt,
	}
}

func toPricingDTOs(items []domain.Pricing) []pricingDTO {
	out := make([]pricingDTO, 0, len(items))
	for _, item := range items {
		out = append(out, toPricingDTO(item))
	}
	return out
}

func toAuditDTOs(items []domain.AuditEntry) []auditDTO {
	out := make([]auditDTO, 0, len(items))
	for _, entry := range items {
		out = append(out, auditDTO{
			ID: entry.ID, ActorID: entry.ActorID, ActorRole: entry.ActorRole,
			Action: entry.Action, Entity: entry.Entity, EntityID: entry.EntityID,
			Before: entry.Before, After: entry.After, IP: entry.IP, CreatedAt: entry.CreatedAt,
		})
	}
	return out
}

func toEarningsDTO(earnings domain.DriverEarnings) earningsDTO {
	return earningsDTO{
		Date:           earnings.Date.Format("2006-01-02"),
		TotalTrips:     earnings.TotalTrips,
		TotalFareIDR:   earnings.TotalFareIDR,
		CompletedTrips: earnings.CompletedTrips,
		CancelledTrips: earnings.CancelledTrips,
		Items:          toTripDTOs(earnings.Items),
	}
}

// toAdminUserDTO menyusun representasi akun untuk panel admin.
func toAdminUserDTO(user *domain.User, driver *domain.Driver) adminUserDTO {
	dto := adminUserDTO{
		ID: user.ID, Email: user.Email, Phone: user.Phone, FullName: user.FullName,
		Roles: user.Roles, Status: user.Status, CreatedAt: user.CreatedAt,
	}
	if driver != nil {
		converted := toDriverDTO(driver)
		dto.Driver = &converted
	}
	return dto
}
