package geocode

import (
	"context"
	"log/slog"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Chain merangkai dua penyedia geocoding: mencoba Primary lebih dahulu, lalu
// jatuh ke Fallback bila Primary gagal atau mengembalikan hasil kosong. Ini
// membuat layanan tetap berjalan (mis. Google Maps kuota habis) tanpa gagal.
type Chain struct {
	primary  Geocoder
	fallback Geocoder
	log      *slog.Logger
}

// NewChain membuat rantai geocoding. Kedua penyedia boleh nil; nil akan
// dilewati sehingga rantai cukup memakai penyedia yang tersedia.
func NewChain(primary, fallback Geocoder, log *slog.Logger) *Chain {
	if log == nil {
		log = slog.Default()
	}
	return &Chain{primary: primary, fallback: fallback, log: log}
}

var _ Geocoder = (*Chain)(nil)

// Search mencoba Primary lalu Fallback.
func (c *Chain) Search(ctx context.Context, query string, limit int) ([]Place, error) {
	if c.primary != nil {
		places, err := c.primary.Search(ctx, query, limit)
		if err == nil && len(places) > 0 {
			return places, nil
		}
		c.warn("search", err)
	}
	if c.fallback != nil {
		return c.fallback.Search(ctx, query, limit)
	}
	return []Place{}, nil
}

// Reverse mencoba Primary lalu Fallback.
func (c *Chain) Reverse(ctx context.Context, point domain.GeoPoint) (*Place, error) {
	if c.primary != nil {
		place, err := c.primary.Reverse(ctx, point)
		if err == nil && place != nil && place.DisplayName != "" {
			return place, nil
		}
		c.warn("reverse", err)
	}
	if c.fallback != nil {
		return c.fallback.Reverse(ctx, point)
	}
	return nil, domain.ErrNotFound("alamat")
}

func (c *Chain) warn(op string, err error) {
	if err == nil {
		return
	}
	c.log.Warn("geocoding utama gagal, memakai cadangan", "op", op, "error", err)
}
