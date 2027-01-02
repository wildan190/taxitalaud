package geocode

import (
	"context"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Geocoder adalah kontrak layanan geocoding yang dipakai lapisan HTTP. Baik
// klien Nominatim maupun Google Maps memenuhi antarmuka ini, sehingga penyedia
// dapat ditukar (atau dirantai sebagai cadangan) tanpa mengubah pemanggil.
type Geocoder interface {
	// Search mencari lokasi berdasarkan kata kunci alamat (forward geocoding).
	Search(ctx context.Context, query string, limit int) ([]Place, error)
	// Reverse menamai sebuah koordinat menjadi alamat (reverse geocoding).
	Reverse(ctx context.Context, point domain.GeoPoint) (*Place, error)
}

var _ Geocoder = (*Client)(nil)
