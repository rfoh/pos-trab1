package storage

import (
	"context"
	"time"
)

// Storage defines the strategy interface for rate limiter persistence.
// Implementations can be swapped without changing the rate limiter business logic.
type Storage interface {
	// Increment atomically increments the request counter for the given key
	// within the specified time window. Returns the new counter value.
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)

	// IsBlocked checks if the given key is currently blocked.
	IsBlocked(ctx context.Context, key string) (bool, error)

	// Block marks the given key as blocked for the specified duration.
	Block(ctx context.Context, key string, duration time.Duration) error

	// Reset clears the request counter for the given key.
	// Called when a key is blocked so the client gets a fresh window after unblocking.
	Reset(ctx context.Context, key string) error
}
