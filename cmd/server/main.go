package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"ratelimiter/internal/config"
	"ratelimiter/internal/limiter"
	"ratelimiter/internal/middleware"
	"ratelimiter/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	redisStorage := storage.NewRedisStorage(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)

	rl := limiter.New(redisStorage, cfg.RateLimitIP, cfg.RateLimitToken, cfg.BlockDuration)

	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(middleware.RateLimit(rl))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Hello! Rate Limiter is active.")
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	})

	addr := ":" + cfg.ServerPort
	log.Printf("Server starting on %s", addr)
	log.Printf("Limits → IP: %d req/s | Token: %d req/s | Block duration: %s",
		cfg.RateLimitIP, cfg.RateLimitToken, cfg.BlockDuration)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
