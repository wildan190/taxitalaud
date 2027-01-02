package routing

import (
	"context"
	"log/slog"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// Router adalah kontrak perutean yang dipakai layanan trips. Baik OSRM maupun
// Google Routes memenuhinya sehingga keduanya dapat ditukar/dirantai.
type Router interface {
	Route(ctx context.Context, from, to domain.GeoPoint) (domain.RouteMetrics, error)
}

// Chain merangkai dua penyedia perutean: mencoba Primary dahulu, lalu jatuh ke
// Fallback bila Primary gagal (mis. kuota Google habis). Dengan begitu estimasi
// jarak/durasi tetap tersedia selama salah satu penyedia hidup.
type Chain struct {
	primary  Router
	fallback Router
	log      *slog.Logger
}

// NewChain membuat rantai perutean. Penyedia boleh nil; nil akan dilewati.
func NewChain(primary, fallback Router, log *slog.Logger) *Chain {
	if log == nil {
		log = slog.Default()
	}
	return &Chain{primary: primary, fallback: fallback, log: log}
}

var _ Router = (*Chain)(nil)

// Route mencoba Primary lebih dahulu, lalu Fallback.
func (c *Chain) Route(ctx context.Context, from, to domain.GeoPoint) (domain.RouteMetrics, error) {
	if c.primary != nil {
		metrics, err := c.primary.Route(ctx, from, to)
		if err == nil {
			return metrics, nil
		}
		c.log.Warn("perutean utama gagal, memakai cadangan", "error", err)
	}
	if c.fallback != nil {
		return c.fallback.Route(ctx, from, to)
	}
	return domain.RouteMetrics{}, domain.ErrNotFound("rute")
}
