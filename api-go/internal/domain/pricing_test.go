package domain

import "testing"

func taxiPricing() Pricing {
	return Pricing{
		ID: "prc-taxi", VehicleType: VehicleTaxi,
		BaseFare: 12000, PerKM: 6000, PerMinute: 500,
		MinimumFare: 25000, SurgeMultiplier: 1, CancelFee: 5000, Active: true,
	}
}

func TestQuoteFromDistance(t *testing.T) {
	pricing := taxiPricing()

	t.Run("tarif di atas minimum", func(t *testing.T) {
		quote := pricing.QuoteFromDistance(2, 5)
		// 12000 + 6000*2 + 500*5 = 26500 (di atas minimum 25000)
		if quote.DistanceFare != 12000 {
			t.Fatalf("distance_fare = %d, ingin 12000", quote.DistanceFare)
		}
		if quote.TimeFare != 2500 {
			t.Fatalf("time_fare = %d, ingin 2500", quote.TimeFare)
		}
		if quote.Subtotal != 26500 {
			t.Fatalf("subtotal = %d, ingin 26500", quote.Subtotal)
		}
		if quote.MinimumTopUp != 0 {
			t.Fatalf("minimum_top_up = %d, ingin 0", quote.MinimumTopUp)
		}
		if quote.Total != 26500 {
			t.Fatalf("total = %d, ingin 26500", quote.Total)
		}
		if quote.Currency != "IDR" {
			t.Fatalf("currency = %q, ingin IDR", quote.Currency)
		}
	})

	t.Run("dinaikkan ke tarif minimum", func(t *testing.T) {
		quote := pricing.QuoteFromDistance(1, 2)
		// 12000 + 6000 + 1000 = 19000 < minimum 25000
		if quote.Subtotal != 19000 {
			t.Fatalf("subtotal = %d, ingin 19000", quote.Subtotal)
		}
		if quote.MinimumTopUp != 6000 {
			t.Fatalf("minimum_top_up = %d, ingin 6000", quote.MinimumTopUp)
		}
		if quote.Total != 25000 {
			t.Fatalf("total = %d, ingin 25000", quote.Total)
		}
	})

	t.Run("surge multiplier menaikkan tarif", func(t *testing.T) {
		surged := pricing
		surged.SurgeMultiplier = 2
		quote := surged.QuoteFromDistance(2, 5)
		// subtotal 26500 * 2 = 53000
		if quote.SurgeAmount != 26500 {
			t.Fatalf("surge_amount = %d, ingin 26500", quote.SurgeAmount)
		}
		if quote.Total != 53000 {
			t.Fatalf("total = %d, ingin 53000", quote.Total)
		}
	})

	t.Run("nilai negatif dirapikan ke nol", func(t *testing.T) {
		quote := pricing.QuoteFromDistance(-1, -1)
		if quote.DistanceFare != 0 || quote.TimeFare != 0 {
			t.Fatalf("jarak/durasi negatif harus dianggap nol, dapat %+v", quote)
		}
	})
}

func TestPricingValidate(t *testing.T) {
	valid := taxiPricing()
	if err := valid.Validate(); err != nil {
		t.Fatalf("konfigurasi tarif yang sah ditolak: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Pricing)
	}{
		{"jenis kendaraan tak dikenal", func(p *Pricing) { p.VehicleType = "BECAK" }},
		{"per km nol", func(p *Pricing) { p.PerKM = 0 }},
		{"minimum lebih kecil dari dasar", func(p *Pricing) { p.MinimumFare = 1000 }},
		{"surge di luar rentang", func(p *Pricing) { p.SurgeMultiplier = 9 }},
		{"biaya batal negatif", func(p *Pricing) { p.CancelFee = -1 }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pricing := taxiPricing()
			tc.mutate(&pricing)
			if err := pricing.Validate(); err == nil {
				t.Fatal("konfigurasi tidak sah harusnya ditolak")
			}
		})
	}
}
