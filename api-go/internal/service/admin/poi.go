package admin

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
)

// POIs mengambil titik penting (termasuk nonaktif) untuk panel admin dengan
// paginasi, sekaligus total keseluruhan untuk navigasi halaman.
func (s *Service) POIs(ctx context.Context, limit, offset int) ([]domain.POI, int, error) {
	return s.pois.ListAll(ctx, limit, offset)
}

// CreatePOI membuat titik penting baru.
func (s *Service) CreatePOI(ctx context.Context, actor Actor, in POIInput) (*domain.POI, error) {
	poi, err := poiFromInput(in)
	if err != nil {
		return nil, err
	}
	poi.ID = uuid.NewString()
	if err := s.pois.Create(ctx, poi); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "poi.create", "poi", poi.ID, nil, map[string]any{
		"name": poi.Name, "category": string(poi.Category), "island": poi.Island,
	})
	return poi, nil
}

// UpdatePOI mengubah titik penting yang sudah ada.
func (s *Service) UpdatePOI(ctx context.Context, actor Actor, poiID string, in POIInput) (*domain.POI, error) {
	poi, err := poiFromInput(in)
	if err != nil {
		return nil, err
	}
	poi.ID = poiID
	if err := s.pois.Update(ctx, poi); err != nil {
		return nil, err
	}
	s.record(ctx, actor, "poi.update", "poi", poi.ID, nil, map[string]any{
		"name": poi.Name, "category": string(poi.Category), "island": poi.Island,
	})
	return poi, nil
}

// DeletePOI menghapus titik penting.
func (s *Service) DeletePOI(ctx context.Context, actor Actor, poiID string) error {
	if err := s.pois.Delete(ctx, poiID); err != nil {
		return err
	}
	s.record(ctx, actor, "poi.delete", "poi", poiID, nil, nil)
	return nil
}

// poiFromInput memvalidasi payload admin menjadi entitas POI.
// Nama dan kategori wajib diisi, dan koordinat harus berada di dalam kotak
// pembatas wilayah Kabupaten Kepulauan Talaud.
func poiFromInput(in POIInput) (*domain.POI, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, domain.ErrValidation("nama poi wajib diisi")
	}
	category := domain.POICategory(strings.ToUpper(strings.TrimSpace(in.Category)))
	if !category.Valid() {
		return nil, domain.ErrValidation("kategori poi tidak dikenal")
	}
	island := strings.TrimSpace(in.Island)
	if island == "" {
		return nil, domain.ErrValidation("pulau poi wajib diisi")
	}
	point := domain.GeoPoint{Lat: in.Lat, Lng: in.Lng}
	if !point.Valid() || !talaudBounds.Contains(point) {
		return nil, domain.ErrValidation("koordinat poi harus berada di wilayah Kepulauan Talaud")
	}
	return &domain.POI{
		Name: name, Category: category, Island: island,
		Address: strings.TrimSpace(in.Address), Point: point, Active: true,
	}, nil
}

// talaudBounds adalah kotak pembatas wilayah Kabupaten Kepulauan Talaud
// (lat 3.63–5.60, lng 126.55–127.17) untuk validasi cepat koordinat POI.
var talaudBounds = domain.BoundingBox{MinLat: 3.63, MinLng: 126.55, MaxLat: 5.60, MaxLng: 127.17}
