package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// RateLimitIP is the maximum number of requests per second allowed per IP address.
	RateLimitIP int

	// RateLimitToken is the maximum number of requests per second allowed per token.
	// Token limits override IP limits (Rule of Gold).
	RateLimitToken int

	// BlockDuration is how long a client stays blocked after exceeding the rate limit.
	BlockDuration time.Duration

	// Redis connection settings.
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// ServerPort is the HTTP server port.
	ServerPort string
}

// Load reads configuration from environment variables, optionally from a .env file.
func Load() (*Config, error) {
	// Attempt to load .env file; silently ignore if not present
	_ = godotenv.Load()

	blockSecs := getEnvInt("BLOCK_DURATION_SECONDS", 300)

	return &Config{
		RateLimitIP:    getEnvInt("RATE_LIMIT_IP", 10),
		RateLimitToken: getEnvInt("RATE_LIMIT_TOKEN", 100),
		BlockDuration:  time.Duration(blockSecs) * time.Second,
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:  getEnv("REDIS_PASSWORD", ""),
		RedisDB:        getEnvInt("REDIS_DB", 0),
		ServerPort:     getEnv("SERVER_PORT", "8080"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultValue
}
