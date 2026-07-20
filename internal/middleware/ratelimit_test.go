package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ratelimiter/internal/limiter"
	"ratelimiter/internal/middleware"
	"ratelimiter/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHandler(ipLimit, tokenLimit int) http.Handler {
	s := storage.NewMemoryStorage()
	rl := limiter.New(s, ipLimit, tokenLimit, 5*time.Minute)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok")) //nolint:errcheck
	})
	return middleware.RateLimit(rl)(next)
}

func TestMiddleware_AllowsRequestsWithinLimit(t *testing.T) {
	handler := newHandler(5, 10)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:5000"
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "ok", rr.Body.String())
}

func TestMiddleware_Returns429WhenIPLimitExceeded(t *testing.T) {
	handler := newHandler(2, 10)

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.1:5000"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code, "request %d should be OK", i+1)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:5000"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	assert.Equal(t, "you have reached the maximum number of requests or actions allowed within a certain time frame", rr.Body.String())
}

// TestMiddleware_TokenOverridesIPLimit verifies the "Rule of Gold":
// token configuration overrides IP limits.
func TestMiddleware_TokenOverridesIPLimit(t *testing.T) {
	// IP limit = 1, token limit = 5
	handler := newHandler(1, 5)

	// With token, 5 requests should be allowed even though IP limit is 1
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.1:5000"
		req.Header.Set("API_KEY", "test-token-abc")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		assert.Equal(t, http.StatusOK, rr.Code, "request %d with token should be OK", i+1)
	}

	// 6th request with same token should be blocked
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:5000"
	req.Header.Set("API_KEY", "test-token-abc")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	assert.Equal(t, "you have reached the maximum number of requests or actions allowed within a certain time frame", rr.Body.String())
}

func TestMiddleware_DifferentIPsAreIsolated(t *testing.T) {
	handler := newHandler(2, 10)

	// IP1 exhausts its limit
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.1:5000"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
	}

	// IP2 should still be allowed
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.2:5000"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code, "different IP should not be affected")
}

func TestMiddleware_ExactBlockedMessage(t *testing.T) {
	handler := newHandler(1, 10)

	// First request allowed
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:5000"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)

	// Second request blocked
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:5000"
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusTooManyRequests, rr.Code)
	assert.Equal(t,
		"you have reached the maximum number of requests or actions allowed within a certain time frame",
		rr.Body.String(),
	)
}

func TestMiddleware_XForwardedForHeader(t *testing.T) {
	handler := newHandler(1, 10)

	// Both requests should appear as the same IP via X-Forwarded-For
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.99.99.99:5000"
		req.Header.Set("X-Forwarded-For", "192.168.1.100, 10.99.99.99")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if i == 0 {
			assert.Equal(t, http.StatusOK, rr.Code)
		} else {
			assert.Equal(t, http.StatusTooManyRequests, rr.Code)
		}
	}
}
