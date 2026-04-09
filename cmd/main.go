package main

import (
	"log"
	"net/http"

	"api-security-gateway/internal/config"
	"api-security-gateway/internal/metrics"
	"api-security-gateway/internal/middleware"
	"api-security-gateway/internal/proxy"
	"api-security-gateway/internal/store"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Chain(h http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

func main() {
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	redisClient := store.NewRedis(cfg.Redis.Address)

	proxyInstance, err := proxy.NewReverseProxy(cfg.Target)
	if err != nil {
		log.Fatal(err)
	}

	handler := Chain(
		proxyInstance,
		metrics.MetricsMiddleware,
		middleware.AnomalyDetection(cfg),
		middleware.JWTAuth(cfg),
		middleware.RateLimit(cfg, redisClient),
	)

	http.Handle("/", handler)
	http.Handle("/metrics", promhttp.Handler())

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	log.Println("Gateway running on :8080")
	http.ListenAndServe(":8080", nil)
}
