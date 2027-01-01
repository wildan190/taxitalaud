package domain

import "time"

// TripStatus adalah status siklus hidup perjalanan.
//
// Alur normal:
//
//	REQUESTED -> DRIVER_ASSIGNED -> DRIVER_ARRIVING -> IN_PROGRESS -> COMPLETED
//
// Setiap status non-terminal juga boleh berpindah ke CANCELLED.
type TripStatus string

const (
	TripRequested      TripStatus = "REQUESTED"
	TripDriverAssigned TripStatus = "DRIVER_ASSIGNED"
	TripDriverArriving TripStatus = "DRIVER_ARRIVING"
	TripInProgress     TripStatus = "IN_PROGRESS"
	TripCompleted      TripStatus = "COMPLETED"
	TripCancelled      TripStatus = "CANCELLED"
)

// AllTripStatuses memuat seluruh status trip sesuai urutan siklus hidup.
var AllTripStatuses = []TripStatus{
	TripRequested, TripDriverAssigned, TripDriverArriving, TripInProgress, TripCompleted, TripCancelled,
}

// Valid melaporkan apakah status dikenal.
func (s TripStatus) Valid() bool {
	for _, candidate := range AllTripStatuses {
		if candidate == s {
			return true
		}
	}
	return false
}

// IsTerminal melaporkan apakah status tidak dapat berpindah lagi.
func (s TripStatus) IsTerminal() bool {
	return s == TripCompleted || s == TripCancelled
}

// IsActive melaporkan apakah trip masih berjalan.
func (s TripStatus) IsActive() bool {
	return s.Valid() && !s.IsTerminal()
}

var tripTransitions = map[TripStatus][]TripStatus{
	TripRequested:      {TripDriverAssigned, TripCancelled},
	TripDriverAssigned: {TripDriverArriving, TripCancelled},
	TripDriverArriving: {TripInProgress, TripCancelled},
	TripInProgress:     {TripCompleted, TripCancelled},
	TripCompleted:      {},
	TripCancelled:      {},
}

// CanTransitionTo melaporkan apakah perpindahan status diizinkan.
func (s TripStatus) CanTransitionTo(next TripStatus) bool {
	for _, allowed := range tripTransitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

// ParseTripStatus mengubah string menjadi TripStatus dan menolak nilai tak dikenal.
func ParseTripStatus(raw string) (TripStatus, error) {
	status := TripStatus(raw)
	if !status.Valid() {
		return "", ErrValidation("status trip tidak dikenal")
	}
	return status, nil
}

// Trip adalah satu perjalanan penumpang.
type Trip struct {
	ID             string
	PassengerID    string
	PassengerName  string
	DriverID       string
	DriverName     string
	DriverPhone    string
	DriverPlate    string
	Status         TripStatus
	VehicleType    VehicleType
	Pickup         GeoPoint
	PickupAddress  string
	Dropoff        GeoPoint
	DropoffAddress string
	DistanceKM     float64
	DurationMin    float64
	FareIDR        int64
	Quote          Quote
	PaymentMethod  PaymentMethod
	// PaymentOrderID dan PaymentToken adalah jejak transaksi Midtrans Snap
	// untuk trip ini; PaymentStatus merangkum hasilnya.
	PaymentOrderID string
	PaymentToken   string
	PaymentStatus  PaymentStatus
	RatingScore    *int
	RatingComment  string
	CancelReason   string
	CancelledBy    string
	RequestedAt    time.Time
	AssignedAt     *time.Time
	ArrivingAt     *time.Time
	StartedAt      *time.Time
	CompletedAt    *time.Time
	CancelledAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TripEvent mencatat setiap transisi status untuk audit dan replay.
type TripEvent struct {
	ID         int64
	TripID     string
	ActorID    string
	ActorRole  string
	FromStatus TripStatus
	ToStatus   TripStatus
	Payload    map[string]any
	CreatedAt  time.Time
}

// TripFilter membatasi daftar trip pada endpoint monitoring admin
// maupun riwayat perjalanan milik satu akun.
type TripFilter struct {
	Status      []TripStatus
	VehicleType *VehicleType
	PassengerID string
	DriverID    string
	Island      string
	From        *time.Time
	To          *time.Time
	Limit       int
	Offset      int
}

// ActiveTripPoint adalah proyeksi ringkas untuk peta monitoring admin.
type ActiveTripPoint struct {
	TripID        string      `json:"trip_id"`
	Status        TripStatus  `json:"status"`
	VehicleType   VehicleType `json:"vehicle_type"`
	PassengerName string      `json:"passenger_name"`
	DriverName    string      `json:"driver_name"`
	DriverPhone   string      `json:"driver_phone"`
	DriverPoint   *GeoPoint   `json:"driver_point,omitempty"`
	Pickup        GeoPoint    `json:"pickup"`
	Dropoff       GeoPoint    `json:"dropoff"`
	FareIDR       int64       `json:"fare_idr"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// TripStats adalah KPI dashboard admin.
type TripStats struct {
	TripsToday     int     `json:"trips_today"`
	ActiveTrips    int     `json:"active_trips"`
	DriversOnline  int     `json:"drivers_online"`
	CompletedToday int     `json:"completed_today"`
	CancelledToday int     `json:"cancelled_today"`
	CompletionRate float64 `json:"completion_rate"`
	RevenueToday   int64   `json:"revenue_today_idr"`
}

// DriverEarnings adalah rekap pendapatan harian seorang driver.
type DriverEarnings struct {
	Date           time.Time `json:"date"`
	TotalTrips     int       `json:"total_trips"`
	CompletedTrips int       `json:"completed_trips"`
	CancelledTrips int       `json:"cancelled_trips"`
	TotalFareIDR   int64     `json:"total_fare_idr"`
	Items          []Trip    `json:"items"`
}

// TripRating adalah penilaian penumpang atas satu perjalanan yang selesai.
type TripRating struct {
	ID          string
	TripID      string
	PassengerID string
	DriverID    string
	Score       int
	Comment     string
	CreatedAt   time.Time
}
