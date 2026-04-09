package middleware

import (
	"net"
	"net/http"
	"time"

	"api-security-gateway/internal/config"
	"api-security-gateway/internal/store"
)

func RateLimit(cfg *config.Config, redisClient *store.RedisClient) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			ip, _, _ := net.SplitHostPort(r.RemoteAddr)

			allowed, err := redisClient.AllowRequest(
				ip,
				cfg.RateLimit.RPS,
				time.Duration(cfg.Redis.Window)*time.Second,
			)

			if err != nil {
				http.Error(w, "Rate limiter error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				http.Error(w, "Too many requests", http.StatusTooManyRequests)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}