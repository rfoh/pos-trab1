package storage

import (
	"context"
	"sync"
	"time"
)

type counterEntry struct {
	count     int64
	expiresAt time.Time
}

// MemoryStorage is an in-memory implementation of the Storage interface.
// It is intended for testing purposes and should not be used in production.
type MemoryStorage struct {
	mu       sync.Mutex
	counters map[string]*counterEntry
	blocked  map[string]time.Time
}

// NewMemoryStorage creates a new MemoryStorage instance.
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counters: make(map[string]*counterEntry),
		blocked:  make(map[string]time.Time),
	}
}

// Increment atomically increments the counter for the key in the given time window.
func (m *MemoryStorage) Increment(_ context.Context, key string, window time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	if entry, ok := m.counters[key]; ok && now.Before(entry.expiresAt) {
		entry.count++
		return entry.count, nil
	}

	m.counters[key] = &counterEntry{
		count:     1,
		expiresAt: now.Add(window),
	}
	return 1, nil
}

// IsBlocked checks if the key is currently blocked.
func (m *MemoryStorage) IsBlocked(_ context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if expiresAt, ok := m.blocked[key]; ok {
		if time.Now().Before(expiresAt) {
			return true, nil
		}
		delete(m.blocked, key)
	}
	return false, nil
}

// Block marks the key as blocked for the specified duration.
func (m *MemoryStorage) Block(_ context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.blocked[key] = time.Now().Add(duration)
	return nil
}

// Reset deletes the request counter for the given key.
func (m *MemoryStorage) Reset(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.counters, key)
	return nil
}
