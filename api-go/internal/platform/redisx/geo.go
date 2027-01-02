package redisx

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/redis/go-redis/v9"
)

const (
	geoKeyPrefix  = "drivers:geo:online:"
	metaKeyPrefix = "driver:meta:"
)

// GeoIndex adalah indeks posisi driver online berbasis Redis GEO.
//
// Setiap jenis kendaraan memiliki sorted set tersendiri supaya filter
// TAXI/OJEK dapat dilakukan langsung oleh Redis, bukan setelahnya.
type GeoIndex struct {
	client *redis.Client
}

// NewGeoIndex membuat indeks geo baru.
func NewGeoIndex(client *redis.Client) *GeoIndex {
	return &GeoIndex{client: client}
}

func geoKey(vehicle domain.VehicleType) string {
	return geoKeyPrefix + string(vehicle)
}

func metaKey(driverID string) string {
	return metaKeyPrefix + driverID
}

var _ domain.DriverGeoIndex = (*GeoIndex)(nil)

// SetLocation menyimpan posisi driver dan metadata heartbeat dengan TTL.
func (g *GeoIndex) SetLocation(
	ctx context.Context,
	driverID string,
	heartbeat domain.DriverHeartbeat,
	point domain.GeoPoint,
	ttl time.Duration,
) error {
	if !point.Valid() {
		return domain.ErrValidation("koordinat driver tidak valid")
	}
	payload, err := json.Marshal(heartbeat)
	if err != nil {
		return fmt.Errorf("serialisasi heartbeat driver: %w", err)
	}

	pipe := g.client.TxPipeline()
	pipe.GeoAdd(ctx, geoKey(heartbeat.VehicleType), &redis.GeoLocation{
		Name:      driverID,
		Longitude: point.Lng,
		Latitude:  point.Lat,
	})
	// Driver yang bersedia melayani antar paket juga masuk ke indeks GoKirim
	// agar tetap ditawari order GoKirim selain layanan utamanya.
	if heartbeat.CanServeDelivery {
		pipe.GeoAdd(ctx, geoKey(domain.VehicleGoKirim), &redis.GeoLocation{
			Name:      driverID,
			Longitude: point.Lng,
			Latitude:  point.Lat,
		})
	}
	pipe.Set(ctx, metaKey(driverID), payload, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("simpan posisi driver: %w", err)
	}
	return nil
}

// Heartbeat mengambil metadata driver online.
func (g *GeoIndex) Heartbeat(ctx context.Context, driverID string) (*domain.DriverHeartbeat, error) {
	raw, err := g.client.Get(ctx, metaKey(driverID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ambil heartbeat driver: %w", err)
	}
	var heartbeat domain.DriverHeartbeat
	if err := json.Unmarshal(raw, &heartbeat); err != nil {
		return nil, fmt.Errorf("urai heartbeat driver: %w", err)
	}
	return &heartbeat, nil
}

// Remove mengeluarkan driver dari indeks online.
func (g *GeoIndex) Remove(ctx context.Context, driverID string) error {
	heartbeat, err := g.Heartbeat(ctx, driverID)
	if err != nil {
		return err
	}

	pipe := g.client.TxPipeline()
	if heartbeat != nil {
		pipe.ZRem(ctx, geoKey(heartbeat.VehicleType), driverID)
		pipe.ZRem(ctx, geoKey(domain.VehicleGoKirim), driverID)
	} else {
		for _, vehicle := range domain.AllVehicleTypes {
			pipe.ZRem(ctx, geoKey(vehicle), driverID)
		}
	}
	pipe.Del(ctx, metaKey(driverID))
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("hapus posisi driver: %w", err)
	}
	return nil
}

// Search mencari driver terdekat dari sebuah titik.
func (g *GeoIndex) Search(
	ctx context.Context,
	center domain.GeoPoint,
	radiusKM float64,
	vehicleType *domain.VehicleType,
	limit int,
) ([]domain.NearbyDriver, error) {
	if !center.Valid() {
		return nil, domain.ErrValidation("titik pencarian tidak valid")
	}
	if limit <= 0 {
		limit = 10
	}

	types := domain.AllVehicleTypes
	if vehicleType != nil {
		types = []domain.VehicleType{*vehicleType}
	}

	results := make([]domain.NearbyDriver, 0, limit)
	for _, vehicle := range types {
		locations, err := g.client.GeoSearchLocation(ctx, geoKey(vehicle), &redis.GeoSearchLocationQuery{
			GeoSearchQuery: redis.GeoSearchQuery{
				Longitude:  center.Lng,
				Latitude:   center.Lat,
				Radius:     radiusKM,
				RadiusUnit: "km",
				Sort:       "ASC",
				Count:      limit,
			},
			WithDist:  true,
			WithCoord: true,
		}).Result()
		if err != nil && err != redis.Nil {
			return nil, fmt.Errorf("cari driver terdekat: %w", err)
		}
		for _, loc := range locations {
			results = append(results, domain.NearbyDriver{
				DriverID:    loc.Name,
				Point:       domain.GeoPoint{Lat: loc.Latitude, Lng: loc.Longitude},
				DistanceKM:  loc.Dist,
				VehicleType: vehicle,
			})
		}
	}

	sortByDistance(results)
	if len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

// OnlineCount menghitung jumlah driver yang sedang online.
func (g *GeoIndex) OnlineCount(ctx context.Context) (int, error) {
	pipe := g.client.Pipeline()
	taxi := pipe.ZCard(ctx, geoKey(domain.VehicleTaxi))
	ojek := pipe.ZCard(ctx, geoKey(domain.VehicleOjek))
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return 0, fmt.Errorf("hitung driver online: %w", err)
	}
	return int(taxi.Val() + ojek.Val()), nil
}

func sortByDistance(items []domain.NearbyDriver) {
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].DistanceKM < items[j-1].DistanceKM; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}
