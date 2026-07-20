package storage

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStorage implements the Storage interface using Redis.
type RedisStorage struct {
	client *redis.Client
}

// incrScript atomically increments the counter and sets TTL only on the first call,
// maintaining fixed-window semantics without race conditions.
var incrScript = redis.NewScript(`
local current = redis.call('INCR', KEYS[1])
if current == 1 then
    redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return current
`)

// NewRedisStorage creates a new RedisStorage instance.
func NewRedisStorage(addr, password string, db int) *RedisStorage {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisStorage{client: client}
}

// Increment atomically increments the counter for the key in the given time window.
func (r *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	windowSecs := strconv.FormatInt(int64(window.Seconds()), 10)
	result, err := incrScript.Run(ctx, r.client, []string{"counter:" + key}, windowSecs).Int64()
	if err != nil {
		return 0, err
	}
	return result, nil
}

// IsBlocked checks if the key is currently blocked in Redis.
func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	n, err := r.client.Exists(ctx, "blocked:"+key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// Block marks the key as blocked for the specified duration.
func (r *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	return r.client.Set(ctx, "blocked:"+key, 1, duration).Err()
}

// Reset deletes the request counter for the given key.
func (r *RedisStorage) Reset(ctx context.Context, key string) error {
	return r.client.Del(ctx, "counter:"+key).Err()
}
