// Package redisx berisi implementasi port domain di atas Redis 7:
// indeks geo driver, kunci terdistribusi, penyimpanan tawaran order,
// pembatas laju, dan penyimpanan refresh token.
package redisx

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// Options adalah parameter koneksi Redis.
type Options struct {
	Addr     string
	Password string
	DB       int
}

// Open membuat klien Redis dan memastikan server dapat dijangkau.
func Open(ctx context.Context, opts Options, log *slog.Logger) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         opts.Addr,
		Password:     opts.Password,
		DB:           opts.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     20,
	})

	const attempts = 15
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		lastErr = client.Ping(pingCtx).Err()
		cancel()
		if lastErr == nil {
			return client, nil
		}
		log.Warn("redis belum siap, mencoba lagi", "attempt", attempt, "error", lastErr)
		select {
		case <-ctx.Done():
			_ = client.Close()
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	_ = client.Close()
	return nil, fmt.Errorf("redis tidak dapat dijangkau setelah %d percobaan: %w", attempts, lastErr)
}
