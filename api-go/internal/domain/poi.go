package domain

import "time"

// POICategory adalah kategori titik penting di Talaud.
type POICategory string

const (
	POIAirport  POICategory = "AIRPORT"
	POIPort     POICategory = "PORT"
	POIHospital POICategory = "HOSPITAL"
	POIMarket   POICategory = "MARKET"
	POIOffice   POICategory = "GOVERNMENT"
	POISchool   POICategory = "SCHOOL"
	POIHotel    POICategory = "HOTEL"
	POITourism  POICategory = "TOURISM"
	POITerminal POICategory = "TERMINAL"
)

// AllPOICategories memuat seluruh kategori POI yang dikenal.
var AllPOICategories = []POICategory{
	POIAirport, POIPort, POIHospital, POIMarket, POIOffice, POISchool, POIHotel, POITourism, POITerminal,
}

// Valid melaporkan apakah kategori POI dikenal.
func (c POICategory) Valid() bool {
	for _, candidate := range AllPOICategories {
		if candidate == c {
			return true
		}
	}
	return false
}

// POI adalah titik penting yang dipakai sebagai saran titik jemput/tujuan.
type POI struct {
	ID        string
	Name      string
	Category  POICategory
	Island    string
	Address   string
	Point     GeoPoint
	Active    bool
	CreatedAt time.Time
}

// Announcement adalah pengumuman operasional untuk penumpang/driver.
type Announcement struct {
	ID          string
	Title       string
	Body        string
	Audience    string
	Severity    string
	Active      bool
	PublishedAt time.Time
	CreatedBy   string
	CreatedAt   time.Time
}

// AuditEntry adalah catatan aktivitas admin untuk keperluan audit.
type AuditEntry struct {
	ID        int64
	ActorID   string
	ActorRole string
	Action    string
	Entity    string
	EntityID  string
	Before    map[string]any
	After     map[string]any
	IP        string
	UserAgent string
	CreatedAt time.Time
}
