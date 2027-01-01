package redisx

import (
	"context"
	"fmt"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/redis/go-redis/v9"
)

const refreshKeyPrefix = "auth:refresh:"

// RefreshStore menyimpan refresh token yang masih berlaku.
//
// Refresh token disimpan di Redis (bukan hanya di JWT) supaya dapat dicabut
// seketika saat logout, suspend akun, atau switch role.
type RefreshStore struct {
	client *redis.Client
}

// NewRefreshStore membuat penyimpanan refresh token baru.
func NewRefreshStore(client *redis.Client) *RefreshStore {
	return &RefreshStore{client: client}
}

var _ domain.RefreshTokenStore = (*RefreshStore)(nil)

// Save menyimpan refresh token beserta masa berlakunya.
func (s *RefreshStore) Save(ctx context.Context, tokenID, userID string, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = 30 * 24 * time.Hour
	}
	if err := s.client.Set(ctx, refreshKeyPrefix+tokenID, userID, ttl).Err(); err != nil {
		return fmt.Errorf("simpan refresh token: %w", err)
	}
	return nil
}

// UserID mencari pemilik refresh token.
func (s *RefreshStore) UserID(ctx context.Context, tokenID string) (string, bool, error) {
	value, err := s.client.Get(ctx, refreshKeyPrefix+tokenID).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("baca refresh token: %w", err)
	}
	return value, true, nil
}

// Revoke mencabut refresh token.
func (s *RefreshStore) Revoke(ctx context.Context, tokenID string) error {
	if err := s.client.Del(ctx, refreshKeyPrefix+tokenID).Err(); err != nil && err != redis.Nil {
		return fmt.Errorf("cabut refresh token: %w", err)
	}
	return nil
}
