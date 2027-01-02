package domain

import "strings"

// BoatType adalah pilihan jenis perahu untuk layanan charter laut.
type BoatType string

const (
	BoatSpeedboat         BoatType = "SPEEDBOAT"          // Speedboat
	BoatKatinting         BoatType = "KATINTING"          // Katinting (perahu motor kecil)
	BoatPerahuTradisional BoatType = "PERAHU_TRADISIONAL" // Perahu tradisional
	BoatKapalFeri         BoatType = "KAPAL_FERI"         // Kapal feri
)

// AllBoatTypes memuat seluruh jenis perahu yang dapat dipilih.
var AllBoatTypes = []BoatType{BoatSpeedboat, BoatKatinting, BoatPerahuTradisional, BoatKapalFeri}

// boatLabels memetakan jenis perahu ke nama tampilannya.
var boatLabels = map[BoatType]string{
	BoatSpeedboat:         "Speedboat",
	BoatKatinting:         "Katinting",
	BoatPerahuTradisional: "Perahu Tradisional",
	BoatKapalFeri:         "Kapal Feri",
}

// Valid melaporkan apakah jenis perahu dikenal.
func (b BoatType) Valid() bool {
	for _, candidate := range AllBoatTypes {
		if candidate == b {
			return true
		}
	}
	return false
}

// Label mengembalikan nama tampilan jenis perahu.
func (b BoatType) Label() string {
	if label, ok := boatLabels[b]; ok {
		return label
	}
	return string(b)
}

// ParseBoatType mengubah string menjadi BoatType.
func ParseBoatType(raw string) (BoatType, error) {
	value := BoatType(strings.ToUpper(strings.TrimSpace(raw)))
	if !value.Valid() {
		return "", ErrValidation("jenis perahu tidak dikenal")
	}
	return value, nil
}
