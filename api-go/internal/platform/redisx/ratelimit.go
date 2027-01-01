package redisx

import (
	"context"
	"fmt"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/redis/go-redis/v9"
)

// RateLimiter membatasi jumlah permintaan memakai penghitung INCR + EXPIRE.
type RateLimiter struct {
	client *redis.Client
}

// NewRateLimiter membuat pembatas laju baru.
func NewRateLimiter(client *redis.Client) *RateLimiter {
	return &RateLimiter{client: client}
}

var _ domain.RateLimiter = (*RateLimiter)(nil)

// Allow menaikkan penghitung dan melaporkan apakah permintaan masih diizinkan.
func (r *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int, error) {
	if limit <= 0 {
		return true, 0, nil
	}
	if window <= 0 {
		window = time.Minute
	}

	pipe := r.client.TxPipeline()
	countCmd := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, 0, fmt.Errorf("hitung batas laju: %w", err)
	}

	count := int(countCmd.Val())
	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}
	return count <= limit, remaining, nil
}
