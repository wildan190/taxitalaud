package domain

import (
	"strings"
	"time"
)

// VehicleType membedakan layanan taksi dan ojek-taksi.
type VehicleType string

const (
	VehicleTaxi VehicleType = "TAXI"
	VehicleOjek VehicleType = "OJEK"
)

// AllVehicleTypes memuat seluruh jenis layanan yang didukung.
var AllVehicleTypes = []VehicleType{VehicleTaxi, VehicleOjek}

// Valid melaporkan apakah jenis kendaraan dikenal.
func (v VehicleType) Valid() bool {
	for _, candidate := range AllVehicleTypes {
		if candidate == v {
			return true
		}
	}
	return false
}

// ParseVehicleType mengubah string menjadi VehicleType.
func ParseVehicleType(raw string) (VehicleType, error) {
	value := VehicleType(strings.ToUpper(strings.TrimSpace(raw)))
	if !value.Valid() {
		return "", ErrValidation("jenis kendaraan harus TAXI atau OJEK")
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
	UserID         string
	FullName       string
	Phone          string
	LicenseNumber  string
	VehicleType    VehicleType
	VehiclePlate   string
	VehicleBrand   string
	VehicleColor   string
	Status         DriverStatus
	IsOnline       bool
	Rating         float64
	RatingCount    int
	TotalTrips     int
	LastPoint      *GeoPoint
	LastLocationAt *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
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
