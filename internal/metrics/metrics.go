package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	RequestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gateway_requests_total",
			Help: "Total number of requests",
		},
		[]string{"path"},
	)
)

func init() {
	prometheus.MustRegister(RequestCount)
}

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		RequestCount.WithLabelValues(r.URL.Path).Inc()
		next.ServeHTTP(w, r)
	})
}
