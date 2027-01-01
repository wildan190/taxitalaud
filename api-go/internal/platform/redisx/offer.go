package redisx

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/redis/go-redis/v9"
)

// OfferStore menyimpan tawaran order aktif agar tetap dapat diambil driver
// meskipun koneksi WebSocket antar-pulau terputus.
//
// Struktur kunci:
//
//	offer:{tripID}:{driverID}   -> payload JSON, TTL sama dengan masa berlaku tawaran
//	driver:offers:{driverID}    -> sorted set, score = waktu kedaluwarsa (unix)
//	dispatch:offered:{tripID}   -> set driver yang pernah ditawari
//	dispatch:declined:{tripID}  -> set driver yang menolak
type OfferStore struct {
	client *redis.Client
	clock  domain.Clock
}

// NewOfferStore membuat penyimpanan tawaran baru.
func NewOfferStore(client *redis.Client, clock domain.Clock) *OfferStore {
	if clock == nil {
		clock = domain.SystemClock{}
	}
	return &OfferStore{client: client, clock: clock}
}

var _ domain.OfferStore = (*OfferStore)(nil)

func offerDetailKey(tripID, driverID string) string {
	return fmt.Sprintf("offer:%s:%s", tripID, driverID)
}

func driverOffersKey(driverID string) string {
	return "driver:offers:" + driverID
}

func tripOfferedKey(tripID string) string { return "dispatch:offered:" + tripID }

func tripDeclinedKey(tripID string) string { return "dispatch:declined:" + tripID }

// Put menyimpan tawaran baru untuk seorang driver.
func (s *OfferStore) Put(ctx context.Context, offer domain.Offer, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = 45 * time.Second
	}
	payload, err := json.Marshal(offer)
	if err != nil {
		return fmt.Errorf("serialisasi tawaran: %w", err)
	}

	pipe := s.client.TxPipeline()
	pipe.Set(ctx, offerDetailKey(offer.TripID, offer.DriverID), payload, ttl)
	pipe.ZAdd(ctx, driverOffersKey(offer.DriverID), redis.Z{
		Score:  float64(offer.ExpiresAt.Unix()),
		Member: offer.TripID,
	})
	pipe.Expire(ctx, driverOffersKey(offer.DriverID), ttl+time.Minute)
	pipe.SAdd(ctx, tripOfferedKey(offer.TripID), offer.DriverID)
	pipe.Expire(ctx, tripOfferedKey(offer.TripID), ttl+5*time.Minute)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("simpan tawaran: %w", err)
	}
	return nil
}

// List mengembalikan tawaran aktif milik seorang driver.
func (s *OfferStore) List(ctx context.Context, driverID string) ([]domain.Offer, error) {
	now := s.clock.Now().Unix()
	key := driverOffersKey(driverID)

	// Buang entri yang sudah kedaluwarsa agar daftar tetap bersih.
	if err := s.client.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("%d", now)).Err(); err != nil && err != redis.Nil {
		return nil, fmt.Errorf("bersihkan tawaran kedaluwarsa: %w", err)
	}

	tripIDs, err := s.client.ZRange(ctx, key, 0, -1).Result()
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("baca daftar tawaran: %w", err)
	}

	offers := make([]domain.Offer, 0, len(tripIDs))
	for _, tripID := range tripIDs {
		offer, found, err := s.Get(ctx, tripID, driverID)
		if err != nil {
			return nil, err
		}
		if !found {
			_ = s.client.ZRem(ctx, key, tripID).Err()
			continue
		}
		if !offer.ExpiresAt.After(s.clock.Now()) {
			_ = s.client.ZRem(ctx, key, tripID).Err()
			continue
		}
		offers = append(offers, *offer)
	}
	return offers, nil
}

// Get mengambil satu tawaran tertentu.
func (s *OfferStore) Get(ctx context.Context, tripID, driverID string) (*domain.Offer, bool, error) {
	raw, err := s.client.Get(ctx, offerDetailKey(tripID, driverID)).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("ambil tawaran: %w", err)
	}
	var offer domain.Offer
	if err := json.Unmarshal(raw, &offer); err != nil {
		return nil, false, fmt.Errorf("urai tawaran: %w", err)
	}
	return &offer, true, nil
}

// Delete menghapus satu tawaran.
func (s *OfferStore) Delete(ctx context.Context, tripID, driverID string) error {
	pipe := s.client.TxPipeline()
	pipe.Del(ctx, offerDetailKey(tripID, driverID))
	pipe.ZRem(ctx, driverOffersKey(driverID), tripID)
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return fmt.Errorf("hapus tawaran: %w", err)
	}
	return nil
}

// Decline menandai bahwa seorang driver menolak trip tertentu.
func (s *OfferStore) Decline(ctx context.Context, tripID, driverID string, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	pipe := s.client.TxPipeline()
	pipe.SAdd(ctx, tripDeclinedKey(tripID), driverID)
	pipe.Expire(ctx, tripDeclinedKey(tripID), ttl)
	pipe.Del(ctx, offerDetailKey(tripID, driverID))
	pipe.ZRem(ctx, driverOffersKey(driverID), tripID)
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return fmt.Errorf("catat penolakan tawaran: %w", err)
	}
	return nil
}

// HasDeclined melaporkan apakah driver pernah menolak trip tersebut.
func (s *OfferStore) HasDeclined(ctx context.Context, tripID, driverID string) (bool, error) {
	declined, err := s.client.SIsMember(ctx, tripDeclinedKey(tripID), driverID).Result()
	if err != nil && err != redis.Nil {
		return false, fmt.Errorf("cek penolakan tawaran: %w", err)
	}
	return declined, nil
}

// ClearTrip membersihkan seluruh tawaran dan daftar tolak sebuah trip.
func (s *OfferStore) ClearTrip(ctx context.Context, tripID string, driverIDs []string) error {
	pipe := s.client.TxPipeline()
	for _, driverID := range driverIDs {
		pipe.Del(ctx, offerDetailKey(tripID, driverID))
		pipe.ZRem(ctx, driverOffersKey(driverID), tripID)
	}
	pipe.Del(ctx, tripOfferedKey(tripID))
	pipe.Del(ctx, tripDeclinedKey(tripID))
	if _, err := pipe.Exec(ctx); err != nil && err != redis.Nil {
		return fmt.Errorf("bersihkan tawaran trip: %w", err)
	}
	return nil
}
