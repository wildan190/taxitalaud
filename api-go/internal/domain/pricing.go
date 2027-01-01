package domain

import (
	"math"
	"time"
)

// Pricing adalah konfigurasi tarif per jenis layanan.
type Pricing struct {
	ID              string
	VehicleType     VehicleType
	BaseFare        int64
	PerKM           int64
	PerMinute       int64
	MinimumFare     int64
	SurgeMultiplier float64
	CancelFee       int64
	Active          bool
	UpdatedBy       string
	UpdatedAt       time.Time
}

// Validate memastikan konfigurasi tarif masuk akal sebelum disimpan.
func (p Pricing) Validate() error {
	if !p.VehicleType.Valid() {
		return ErrValidation("jenis kendaraan tidak dikenal")
	}
	if p.BaseFare < 0 {
		return ErrValidation("tarif dasar tidak boleh negatif")
	}
	if p.PerKM <= 0 {
		return ErrValidation("tarif per km harus lebih besar dari nol")
	}
	if p.PerMinute < 0 {
		return ErrValidation("tarif per menit tidak boleh negatif")
	}
	if p.MinimumFare < p.BaseFare {
		return ErrValidation("tarif minimum tidak boleh lebih kecil dari tarif dasar")
	}
	if p.SurgeMultiplier < 1 || p.SurgeMultiplier > 5 {
		return ErrValidation("surge multiplier harus di antara 1.00 dan 5.00")
	}
	if p.CancelFee < 0 {
		return ErrValidation("biaya pembatalan tidak boleh negatif")
	}
	return nil
}

// Quote adalah rincian estimasi tarif yang ditampilkan ke penumpang.
type Quote struct {
	PricingID       string      `json:"pricing_id"`
	VehicleType     VehicleType `json:"vehicle_type"`
	DistanceKM      float64     `json:"distance_km"`
	DurationMin     float64     `json:"duration_min"`
	BaseFare        int64       `json:"base_fare"`
	DistanceFare    int64       `json:"distance_fare"`
	TimeFare        int64       `json:"time_fare"`
	Subtotal        int64       `json:"subtotal"`
	SurgeMultiplier float64     `json:"surge_multiplier"`
	SurgeAmount     int64       `json:"surge_amount"`
	MinimumFare     int64       `json:"minimum_fare"`
	MinimumTopUp    int64       `json:"minimum_top_up"`
	Total           int64       `json:"total"`
	Currency        string      `json:"currency"`
}

// QuoteFromDistance menghitung estimasi tarif.
//
// Rumus: (base + per_km * jarak + per_menit * durasi) * surge,
// lalu dinaikkan ke tarif minimum bila hasilnya kurang.
// Pembulatan akhir ke ratusan rupiah terdekat.
func (p Pricing) QuoteFromDistance(distanceKM, durationMin float64) Quote {
	if distanceKM < 0 {
		distanceKM = 0
	}
	if durationMin < 0 {
		durationMin = 0
	}

	distanceFare := int64(math.Round(float64(p.PerKM) * distanceKM))
	timeFare := int64(math.Round(float64(p.PerMinute) * durationMin))
	subtotal := p.BaseFare + distanceFare + timeFare

	surge := p.SurgeMultiplier
	if surge < 1 {
		surge = 1
	}
	surged := int64(math.Round(float64(subtotal) * surge))

	total := surged
	var topUp int64
	if p.MinimumFare > total {
		topUp = p.MinimumFare - total
		total = p.MinimumFare
	}
	total = roundToHundreds(total)

	return Quote{
		PricingID:       p.ID,
		VehicleType:     p.VehicleType,
		DistanceKM:      distanceKM,
		DurationMin:     durationMin,
		BaseFare:        p.BaseFare,
		DistanceFare:    distanceFare,
		TimeFare:        timeFare,
		Subtotal:        subtotal,
		SurgeMultiplier: surge,
		SurgeAmount:     surged - subtotal,
		MinimumFare:     p.MinimumFare,
		MinimumTopUp:    topUp,
		Total:           total,
		Currency:        "IDR",
	}
}

func roundToHundreds(value int64) int64 {
	if value <= 0 {
		return 0
	}
	return int64(math.Round(float64(value)/100.0)) * 100
}
