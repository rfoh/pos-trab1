package limiter_test

import (
	"context"
	"testing"
	"time"

	"ratelimiter/internal/limiter"
	"ratelimiter/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimiter_AllowsWithinIPLimit(t *testing.T) {
	s := storage.NewMemoryStorage()
	rl := limiter.New(s, 3, 10, 5*time.Minute)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		result, err := rl.Allow(ctx, "127.0.0.1", "")
		require.NoError(t, err)
		assert.True(t, result.Allowed, "request %d should be allowed", i+1)
	}
}

func TestRateLimiter_BlocksWhenIPLimitExceeded(t *testing.T) {
	s := storage.NewMemoryStorage()
	rl := limiter.New(s, 3, 10, 5*time.Minute)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, err := rl.Allow(ctx, "127.0.0.1", "")
		require.NoError(t, err)
	}

	result, err := rl.Allow(ctx, "127.0.0.1", "")
	require.NoError(t, err)
	assert.False(t, result.Allowed, "request should be blocked after exceeding IP limit")
}

func TestRateLimiter_AllowsWithinTokenLimit(t *testing.T) {
	s := storage.NewMemoryStorage()
	// IP limit is 1, token limit is 5
	rl := limiter.New(s, 1, 5, 5*time.Minute)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		result, err := rl.Allow(ctx, "127.0.0.1", "my-token")
		require.NoError(t, err)
		assert.True(t, result.Allowed, "request %d should be allowed with token", i+1)
	}
}

func TestRateLimiter_BlocksWhenTokenLimitExceeded(t *testing.T) {
	s := storage.NewMemoryStorage()
	rl := limiter.New(s, 10, 2, 5*time.Minute)
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		_, err := rl.Allow(ctx, "127.0.0.1", "my-token")
		require.NoError(t, err)
	}

	result, err := rl.Allow(ctx, "127.0.0.1", "my-token")
	require.NoError(t, err)
	assert.False(t, result.Allowed, "request should be blocked after exceeding token limit")
}

// TestRateLimiter_TokenOverridesIP verifies the "Rule of Gold":
// token limits take precedence over IP limits.
func TestRateLimiter_TokenOverridesIP(t *testing.T) {
	s := storage.NewMemoryStorage()
	// IP limit is very low (1), but token limit is higher (5)
	rl := limiter.New(s, 1, 5, 5*time.Minute)
	ctx := context.Background()

	// With a token, up to 5 requests should be allowed even though IP limit is 1
	for i := 0; i < 5; i++ {
		result, err := rl.Allow(ctx, "127.0.0.1", "high-limit-token")
		require.NoError(t, err)
		assert.True(t, result.Allowed, "request %d should be allowed by token limit", i+1)
	}

	// 6th request with same token should be blocked
	result, err := rl.Allow(ctx, "127.0.0.1", "high-limit-token")
	require.NoError(t, err)
	assert.False(t, result.Allowed, "6th request should be blocked by token limit")

	// IP-only requests (different IP) are still limited at 1 req/s
	result, err = rl.Allow(ctx, "192.168.1.1", "")
	require.NoError(t, err)
	assert.True(t, result.Allowed, "first IP-only request should be allowed")

	result, err = rl.Allow(ctx, "192.168.1.1", "")
	require.NoError(t, err)
	assert.False(t, result.Allowed, "second IP-only request should be blocked (IP limit = 1)")
}

func TestRateLimiter_IPandTokenAreIsolated(t *testing.T) {
	s := storage.NewMemoryStorage()
	rl := limiter.New(s, 2, 5, 5*time.Minute)
	ctx := context.Background()

	// Exhaust IP limit for 127.0.0.1
	rl.Allow(ctx, "127.0.0.1", "") //nolint:errcheck
	rl.Allow(ctx, "127.0.0.1", "") //nolint:errcheck
	result, _ := rl.Allow(ctx, "127.0.0.1", "")
	assert.False(t, result.Allowed, "IP should be blocked")

	// Token requests from same IP should still work (different key)
	result, err := rl.Allow(ctx, "127.0.0.1", "my-token")
	require.NoError(t, err)
	assert.True(t, result.Allowed, "token request should be allowed even if IP is blocked")
}

func TestRateLimiter_BlockDurationExpiry(t *testing.T) {
	s := storage.NewMemoryStorage()
	rl := limiter.New(s, 1, 10, 100*time.Millisecond) // 100ms block
	ctx := context.Background()

	// Exceed IP limit
	rl.Allow(ctx, "10.0.0.1", "") //nolint:errcheck
	rl.Allow(ctx, "10.0.0.1", "") //nolint:errcheck // exceeds limit → block

	result, err := rl.Allow(ctx, "10.0.0.1", "")
	require.NoError(t, err)
	assert.False(t, result.Allowed, "should be blocked")

	// Wait for block to expire
	time.Sleep(150 * time.Millisecond)

	result, err = rl.Allow(ctx, "10.0.0.1", "")
	require.NoError(t, err)
	assert.True(t, result.Allowed, "should be allowed after block expires")
}

func TestRateLimiter_DifferentIPsAreIsolated(t *testing.T) {
	s := storage.NewMemoryStorage()
	rl := limiter.New(s, 1, 10, 5*time.Minute)
	ctx := context.Background()

	// Exhaust IP1 limit
	rl.Allow(ctx, "10.0.0.1", "") //nolint:errcheck
	rl.Allow(ctx, "10.0.0.1", "") //nolint:errcheck

	// IP2 should be unaffected
	result, err := rl.Allow(ctx, "10.0.0.2", "")
	require.NoError(t, err)
	assert.True(t, result.Allowed, "different IP should not be affected by IP1 block")
}
