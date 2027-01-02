package httpapi

import (
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// ---------------------------------------------------------------------------
// Driver
// ---------------------------------------------------------------------------

type driverDTO struct {
	UserID           string              `json:"user_id"`
	FullName         string              `json:"full_name"`
	Phone            string              `json:"phone,omitempty"`
	LicenseNumber    string              `json:"license_number"`
	VehicleType      domain.VehicleType  `json:"vehicle_type"`
	VehiclePlate     string              `json:"vehicle_plate"`
	VehicleBrand     string              `json:"vehicle_brand,omitempty"`
	VehicleColor     string              `json:"vehicle_color,omitempty"`
	CanServeDelivery bool                `json:"can_serve_delivery"`
	Status           domain.DriverStatus `json:"status"`
	IsOnline         bool                `json:"is_online"`
	Rating           float64             `json:"rating"`
	RatingCount      int                 `json:"rating_count"`
	TotalTrips       int                 `json:"total_trips"`
	LastPoint        *domain.GeoPoint    `json:"last_point,omitempty"`
	LastLocationAt   *time.Time          `json:"last_location_at"`
	CreatedAt        time.Time           `json:"created_at"`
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
		UserID:           driver.UserID,
		FullName:         driver.FullName,
		Phone:            driver.Phone,
		LicenseNumber:    driver.LicenseNumber,
		VehicleType:      driver.VehicleType,
		VehiclePlate:     driver.VehiclePlate,
		VehicleBrand:     driver.VehicleBrand,
		VehicleColor:     driver.VehicleColor,
		CanServeDelivery: driver.CanServeDelivery,
		Status:           driver.Status,
		IsOnline:         driver.IsOnline,
		Rating:           driver.Rating,
		RatingCount:      driver.RatingCount,
		TotalTrips:       driver.TotalTrips,
		LastPoint:        driver.LastPoint,
		LastLocationAt:   driver.LastLocationAt,
		CreatedAt:        driver.CreatedAt,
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
