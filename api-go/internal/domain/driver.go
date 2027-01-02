package domain

import (
	"strings"
	"time"
)

// VehicleType membedakan setiap layanan yang tersedia di Taxi Talaud.
type VehicleType string

const (
	VehicleTaxi        VehicleType = "TAXI"         // GoTaksi (mobil)
	VehicleOjek        VehicleType = "OJEK"         // GoOjek
	VehicleTaksiLaut   VehicleType = "TAKSI_LAUT"   // Taksi Laut
	VehicleTaksiXL     VehicleType = "TAKSI_XL"     // Taksi XL (6 kursi)
	VehicleCharterLaut VehicleType = "CHARTER_LAUT" // Charter Laut
	VehicleGoKirim     VehicleType = "GO_KIRIM"     // GoKirim (antar paket)
)

// AllVehicleTypes memuat seluruh jenis layanan yang didukung.
var AllVehicleTypes = []VehicleType{
	VehicleTaxi, VehicleOjek, VehicleTaksiLaut, VehicleTaksiXL, VehicleCharterLaut, VehicleGoKirim,
}

// vehicleLabels memetakan jenis layanan ke nama tampilannya.
var vehicleLabels = map[VehicleType]string{
	VehicleTaxi:        "GoTaksi",
	VehicleOjek:        "GoOjek",
	VehicleTaksiLaut:   "Taksi Laut",
	VehicleTaksiXL:     "Taksi XL",
	VehicleCharterLaut: "Charter Laut",
	VehicleGoKirim:     "GoKirim",
}

// Valid melaporkan apakah jenis kendaraan dikenal.
func (v VehicleType) Valid() bool {
	for _, candidate := range AllVehicleTypes {
		if candidate == v {
			return true
		}
	}
	return false
}

// Label mengembalikan nama tampilan jenis layanan.
func (v VehicleType) Label() string {
	if label, ok := vehicleLabels[v]; ok {
		return label
	}
	return string(v)
}

// IsDelivery melaporkan apakah layanan mengangkut barang (GoKirim) sehingga
// memerlukan keterangan barang yang dikirim.
func (v VehicleType) IsDelivery() bool { return v == VehicleGoKirim }

// CanCarryDelivery melaporkan apakah pengemudi dengan jenis kendaraan ini
// dapat melayani order antar paket (GoKirim) bila ia mengaktifkannya.
func (v VehicleType) CanCarryDelivery() bool {
	return v == VehicleTaxi || v == VehicleOjek || v == VehicleTaksiXL || v == VehicleGoKirim
}

// IsBoat melaporkan apakah layanan memakai perahu (Taksi Laut/Charter Laut).
func (v VehicleType) IsBoat() bool {
	return v == VehicleTaksiLaut || v == VehicleCharterLaut
}

// NeedsBoatType melaporkan apakah layanan mewajibkan pemilihan jenis perahu.
func (v VehicleType) NeedsBoatType() bool { return v == VehicleCharterLaut }

// ParseVehicleType mengubah string menjadi VehicleType.
func ParseVehicleType(raw string) (VehicleType, error) {
	value := VehicleType(strings.ToUpper(strings.TrimSpace(raw)))
	if !value.Valid() {
		return "", ErrValidation("jenis kendaraan tidak dikenal")
	}
	return value, nil
}

// DriverStatus adalah status verifikasi driver.
type DriverStatus string

const (
	DriverStatusPending   DriverStatus = "PENDING"
	DriverStatusApproved  DriverStatus = "APPROVED"
	DriverStatusRejected  DriverStatus = "REJECTED"
	DriverStatusSuspended DriverStatus = "SUSPENDED"
)

// Valid melaporkan apakah status driver dikenal.
func (s DriverStatus) Valid() bool {
	switch s {
	case DriverStatusPending, DriverStatusApproved, DriverStatusRejected, DriverStatusSuspended:
		return true
	}
	return false
}

// CanGoOnline melaporkan apakah driver boleh menerima order.
func (s DriverStatus) CanGoOnline() bool {
	return s == DriverStatusApproved
}

// Driver adalah profil kendaraan + verifikasi milik sebuah akun.
type Driver struct {
	UserID           string
	FullName         string
	Phone            string
	LicenseNumber    string
	VehicleType      VehicleType
	VehiclePlate     string
	VehicleBrand     string
	VehicleColor     string
	CanServeDelivery bool
	Status           DriverStatus
	IsOnline         bool
	Rating           float64
	RatingCount      int
	TotalTrips       int
	LastPoint        *GeoPoint
	LastLocationAt   *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// PointsTo menjadikan posisi terakhir sebagai GeoPoint bila tersedia.
func (d Driver) PointsTo() (GeoPoint, bool) {
	if d.LastPoint == nil {
		return GeoPoint{}, false
	}
	return *d.LastPoint, true
}

// DocumentType adalah jenis berkas verifikasi driver.
type DocumentType string

const (
	DocumentSIM     DocumentType = "SIM"
	DocumentSTNK    DocumentType = "STNK"
	DocumentKTP     DocumentType = "KTP"
	DocumentSKCK    DocumentType = "SKCK"
	DocumentVehicle DocumentType = "FOTO_KENDARAAN"
	DocumentSelfie  DocumentType = "SELFIE"
)

// DriverDocument adalah satu berkas verifikasi milik driver.
type DriverDocument struct {
	ID         string
	DriverID   string
	DocType    DocumentType
	FileURL    string
	Status     DriverStatus
	Note       string
	ReviewedBy string
	ReviewedAt *time.Time
	CreatedAt  time.Time
}

// DriverSummary adalah agregat untuk dashboard admin.
type DriverSummary struct {
	Total    int `json:"total"`
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
	Online   int `json:"online"`
}

// DriverRating adalah rata-rata penilaian terbaru seorang driver.
type DriverRating struct {
	DriverID string  `json:"driver_id"`
	Rating   float64 `json:"rating"`
	Count    int     `json:"rating_count"`
}
