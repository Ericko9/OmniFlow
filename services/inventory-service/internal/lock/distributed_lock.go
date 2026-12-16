// Package lock mengimplementasikan algoritma Distributed Lock (gaya Redis Redlock)
// dengan fencing token unik untuk mencegah race condition & overselling saat
// banyak kasir POS memotong stok produk secara bersamaan.
package lock

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

var (
	// ErrLockAcquireTimeout dikembalikan jika kunci sedang dipegang proses lain hingga batas waktu habis.
	ErrLockAcquireTimeout = errors.New("failed to acquire distributed stock lock within timeout")
	// ErrLockNotOwned dikembalikan jika token pelepasan tidak cocok dengan pemegang kunci aktif.
	ErrLockNotOwned = errors.New("distributed lock is not owned by the provided fencing token")
)

// Lease merepresentasikan kepemilikan kunci terdistribusi aktif beserta fencing token-nya.
type Lease struct {
	ResourceKey  string
	FencingToken string
	ExpiresAt    time.Time
}

// DistributedLocker mendefinisikan kontrak manajer kunci terdistribusi.
type DistributedLocker interface {
	Acquire(ctx context.Context, resourceKey string, ttl time.Duration) (*Lease, error)
	Release(ctx context.Context, lease *Lease) error
}

type lockEntry struct {
	token     string
	expiresAt time.Time
}

// RedlockManager mensimulasikan operasi SET resource token NX PX ttl dan skrip Lua
// pelepasan atomik pada Redis untuk menjamin mutual exclusion per SKU/Outlet.
type RedlockManager struct {
	mu            sync.Mutex
	locks         map[string]lockEntry
	retryInterval time.Duration
}

// NewRedlockManager membuat instance RedlockManager baru.
func NewRedlockManager() *RedlockManager {
	return &RedlockManager{
		locks:         make(map[string]lockEntry),
		retryInterval: 2 * time.Millisecond,
	}
}

// Acquire mencoba mengunci resourceKey dengan spin-backoff hingga konteks kedaluwarsa.
func (m *RedlockManager) Acquire(ctx context.Context, resourceKey string, ttl time.Duration) (*Lease, error) {
	if ttl <= 0 {
		ttl = 5 * time.Second
	}
	token := newFencingToken()

	for {
		now := time.Now().UTC()
		m.mu.Lock()
		current, exists := m.locks[resourceKey]
		if !exists || now.After(current.expiresAt) {
			exp := now.Add(ttl)
			m.locks[resourceKey] = lockEntry{
				token:     token,
				expiresAt: exp,
			}
			m.mu.Unlock()
			return &Lease{
				ResourceKey:  resourceKey,
				FencingToken: token,
				ExpiresAt:    exp,
			}, nil
		}
		m.mu.Unlock()

		select {
		case <-ctx.Done():
			return nil, ErrLockAcquireTimeout
		case <-time.After(m.retryInterval):
		}
	}
}

// Release melepaskan kunci hanya jika FencingToken cocok dengan pemegang kunci saat ini
// (setara dengan skrip Lua Redis: `if redis.call("get",KEYS[1]) == ARGV[1] then return redis.call("del",KEYS[1])`).
func (m *RedlockManager) Release(_ context.Context, lease *Lease) error {
	if lease == nil {
		return ErrLockNotOwned
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	current, exists := m.locks[lease.ResourceKey]
	if !exists || current.token != lease.FencingToken {
		return ErrLockNotOwned
	}

	delete(m.locks, lease.ResourceKey)
	return nil
}

func newFencingToken() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "fencing-" + hex.EncodeToString(b)
}
