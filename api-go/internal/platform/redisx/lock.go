package redisx

import (
	"context"
	"fmt"
	"time"

	"github.com/jetamp/taxi-talaud/api-go/internal/domain"
	"github.com/redis/go-redis/v9"
)

// releaseScript menghapus kunci hanya bila nilainya masih milik pemegang kunci.
// Operasi ini atomik sehingga kunci tidak terhapus karena pemilik baru.
var releaseScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
end
return 0
`)

// LockStore adalah kunci terdistribusi sederhana berbasis SET NX EX.
type LockStore struct {
	client *redis.Client
}

// NewLockStore membuat penyimpanan kunci baru.
func NewLockStore(client *redis.Client) *LockStore {
	return &LockStore{client: client}
}

var _ domain.LockStore = (*LockStore)(nil)

// Acquire mencoba mengambil kunci. Mengembalikan false bila sudah dipegang pihak lain.
func (l *LockStore) Acquire(ctx context.Context, key, owner string, ttl time.Duration) (bool, error) {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	ok, err := l.client.SetNX(ctx, key, owner, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("ambil kunci %s: %w", key, err)
	}
	return ok, nil
}

// Release melepas kunci bila owner masih sama.
func (l *LockStore) Release(ctx context.Context, key, owner string) (bool, error) {
	result, err := releaseScript.Run(ctx, l.client, []string{key}, owner).Int()
	if err != nil && err != redis.Nil {
		return false, fmt.Errorf("lepas kunci %s: %w", key, err)
	}
	return result == 1, nil
}

// Owner mengembalikan pemegang kunci saat ini.
func (l *LockStore) Owner(ctx context.Context, key string) (string, error) {
	owner, err := l.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("baca pemegang kunci %s: %w", key, err)
	}
	return owner, nil
}
