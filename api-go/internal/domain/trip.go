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
//
// Tag JSON memakai snake_case karena struct ini juga dikirim mentah melalui
// WebSocket (domain.Event.Data) dan harus cocok dengan kontrak klien.
type Trip struct {
	ID             string        `json:"id"`
	PassengerID    string        `json:"passenger_id"`
	PassengerName  string        `json:"passenger_name"`
	DriverID       string        `json:"driver_id,omitempty"`
	DriverName     string        `json:"driver_name,omitempty"`
	DriverPhone    string        `json:"driver_phone,omitempty"`
	DriverPlate    string        `json:"driver_plate,omitempty"`
	Status         TripStatus    `json:"status"`
	VehicleType    VehicleType   `json:"vehicle_type"`
	Pickup         GeoPoint      `json:"pickup"`
	PickupAddress  string        `json:"pickup_address,omitempty"`
	Dropoff        GeoPoint      `json:"dropoff"`
	DropoffAddress string        `json:"dropoff_address,omitempty"`
	DistanceKM     float64       `json:"distance_km"`
	DurationMin    float64       `json:"duration_min"`
	FareIDR        int64         `json:"fare_idr"`
	// VoucherCode dan DiscountIDR mencatat potongan voucher yang dipakai pada
	// perjalanan ini. Kosong/0 berarti tanpa voucher.
	VoucherCode string `json:"voucher_code,omitempty"`
	DiscountIDR int64  `json:"discount_idr"`
	// CargoDescription, CargoRecipientName, dan CargoRecipientPhone mencatat
	// keterangan barang untuk layanan antar paket (GoKirim).
	CargoDescription    string `json:"cargo_description,omitempty"`
	CargoRecipientName  string `json:"cargo_recipient_name,omitempty"`
	CargoRecipientPhone string `json:"cargo_recipient_phone,omitempty"`
	// BoatType adalah jenis perahu pilihan untuk layanan charter laut.
	BoatType string `json:"boat_type,omitempty"`
	// Poin: PointsEarned diperoleh saat perjalanan selesai, PointsRedeemed
	// dipakai otomatis saat memesan, dan PointsDiscountIDR adalah potongannya.
	PointsEarned      int64 `json:"points_earned"`
	PointsRedeemed    int64 `json:"points_redeemed"`
	PointsDiscountIDR int64 `json:"points_discount_idr"`
	// DriverFareIDR adalah tarif penuh yang menjadi hak driver (tanpa potongan
	// poin). FareIDR adalah jumlah yang benar-benar dibayar penumpang.
	DriverFareIDR int64         `json:"driver_fare_idr"`
	Quote         Quote         `json:"quote"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	// PaymentOrderID dan PaymentToken adalah jejak transaksi Midtrans Snap
	// untuk trip ini; PaymentStatus merangkum hasilnya. Dua field pertama
	// bersifat internal dan tidak pernah dikirim ke klien.
	PaymentOrderID string        `json:"-"`
	PaymentToken   string        `json:"-"`
	PaymentStatus  PaymentStatus `json:"payment_status"`
	// PaymentChannel, PaymentNumber, dan PaymentQRURL merinci instruksi
	// pembayaran Midtrans Core API (VA/bill/QR) untuk ditampilkan ke penumpang.
	PaymentChannel    string     `json:"payment_channel,omitempty"`
	PaymentNumber     string     `json:"payment_number,omitempty"`
	PaymentBillerCode string     `json:"payment_biller_code,omitempty"`
	PaymentQRURL      string     `json:"payment_qr_url,omitempty"`
	PaymentExpiresAt  *time.Time `json:"payment_expires_at,omitempty"`
	RatingScore    *int          `json:"rating,omitempty"`
	RatingComment  string        `json:"rating_comment,omitempty"`
	CancelReason   string        `json:"cancel_reason,omitempty"`
	CancelledBy    string        `json:"-"`
	RequestedAt    time.Time     `json:"requested_at"`
	AssignedAt     *time.Time    `json:"assigned_at"`
	ArrivingAt     *time.Time    `json:"arriving_at"`
	StartedAt      *time.Time    `json:"started_at"`
	CompletedAt    *time.Time    `json:"completed_at"`
	CancelledAt    *time.Time    `json:"cancelled_at"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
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
