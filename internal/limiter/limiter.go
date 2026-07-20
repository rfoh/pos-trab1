package limiter

import (
	"context"
	"time"

	"ratelimiter/internal/storage"
)

const windowDuration = time.Second

// RateLimiter implements the rate limiting business logic.
// It is decoupled from the HTTP middleware and uses a Storage strategy for persistence.
type RateLimiter struct {
	storage       storage.Storage
	ipLimit       int
	tokenLimit    int
	blockDuration time.Duration
}

// Result contains the outcome of a rate limit check.
type Result struct {
	Allowed bool
	Key     string
	Limit   int
	Current int64
}

// New creates a new RateLimiter with the given storage strategy and limits.
func New(s storage.Storage, ipLimit, tokenLimit int, blockDuration time.Duration) *RateLimiter {
	return &RateLimiter{
		storage:       s,
		ipLimit:       ipLimit,
		tokenLimit:    tokenLimit,
		blockDuration: blockDuration,
	}
}

// Allow checks if the request is allowed based on IP and/or token.
// If a token is provided, it takes precedence over the IP limit (Rule of Gold: Token > IP).
func (r *RateLimiter) Allow(ctx context.Context, ip, token string) (*Result, error) {
	var key string
	var limit int

	// Token takes precedence over IP (Rule of Gold)
	if token != "" {
		key = "token:" + token
		limit = r.tokenLimit
	} else {
		key = "ip:" + ip
		limit = r.ipLimit
	}

	// Check if already blocked
	blocked, err := r.storage.IsBlocked(ctx, key)
	if err != nil {
		return nil, err
	}
	if blocked {
		return &Result{Allowed: false, Key: key, Limit: limit}, nil
	}

	// Increment counter within the current window
	count, err := r.storage.Increment(ctx, key, windowDuration)
	if err != nil {
		return nil, err
	}

	// Check if limit is exceeded
	if count > int64(limit) {
		// Reset the counter so the client gets a fresh window after unblocking
		if err := r.storage.Reset(ctx, key); err != nil {
			return nil, err
		}
		if err := r.storage.Block(ctx, key, r.blockDuration); err != nil {
			return nil, err
		}
		return &Result{Allowed: false, Key: key, Limit: limit, Current: count}, nil
	}

	return &Result{Allowed: true, Key: key, Limit: limit, Current: count}, nil
}
