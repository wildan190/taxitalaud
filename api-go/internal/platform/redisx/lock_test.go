package redisx

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// newTestStore menyiapkan LockStore di atas Redis in-memory (miniredis).
func newTestStore(t *testing.T) *LockStore {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return NewLockStore(client)
}

func TestLockStoreAcquireOnlyOneOwner(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	acquired, err := store.Acquire(ctx, "dispatch:accept:trip-1", "driver-a", 15*time.Second)
	if err != nil {
		t.Fatalf("Acquire error: %v", err)
	}
	if !acquired {
		t.Fatal("driver-a harusnya berhasil mengambil kunci")
	}

	// Pemegang lain tidak boleh mengambil kunci yang sama sebelum dilepas.
	again, err := store.Acquire(ctx, "dispatch:accept:trip-1", "driver-b", 15*time.Second)
	if err != nil {
		t.Fatalf("Acquire error: %v", err)
	}
	if again {
		t.Fatal("kunci masih dipegang driver-a, driver-b tidak boleh berhasil")
	}

	owner, err := store.Owner(ctx, "dispatch:accept:trip-1")
	if err != nil {
		t.Fatalf("Owner error: %v", err)
	}
	if owner != "driver-a" {
		t.Fatalf("pemegang kunci = %q, ingin driver-a", owner)
	}
}

func TestLockStoreReleaseIsOwnerBound(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	if _, err := store.Acquire(ctx, "kunci", "driver-a", 15*time.Second); err != nil {
		t.Fatalf("Acquire error: %v", err)
	}

	// Pemilik lain tidak boleh melepas kunci.
	released, err := store.Release(ctx, "kunci", "driver-b")
	if err != nil {
		t.Fatalf("Release error: %v", err)
	}
	if released {
		t.Fatal("driver-b tidak boleh melepas kunci milik driver-a")
	}

	// Pemilik sah dapat melepas kunci.
	released, err = store.Release(ctx, "kunci", "driver-a")
	if err != nil {
		t.Fatalf("Release error: %v", err)
	}
	if !released {
		t.Fatal("driver-a harusnya berhasil melepas kunci")
	}

	// Setelah dilepas, pemegang baru dapat mengambil kunci.
	acquired, err := store.Acquire(ctx, "kunci", "driver-b", 15*time.Second)
	if err != nil {
		t.Fatalf("Acquire error: %v", err)
	}
	if !acquired {
		t.Fatal("kunci harusnya bebas setelah dilepas")
	}
}

func TestLockStoreTTLExpires(t *testing.T) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := NewLockStore(client)
	ctx := context.Background()

	if _, err := store.Acquire(ctx, "kunci", "driver-a", 15*time.Second); err != nil {
		t.Fatalf("Acquire error: %v", err)
	}

	// Memajukan waktu melampaui TTL harus membebaskan kunci otomatis.
	mr.FastForward(20 * time.Second)

	acquired, err := store.Acquire(ctx, "kunci", "driver-b", 15*time.Second)
	if err != nil {
		t.Fatalf("Acquire error: %v", err)
	}
	if !acquired {
		t.Fatal("kunci harusnya kedaluwarsa dan dapat diambil driver-b")
	}
}
