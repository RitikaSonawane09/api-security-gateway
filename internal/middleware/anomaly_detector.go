package middleware

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"api-security-gateway/internal/config"
)

type LogEntry struct {
	IP        string `json:"ip"`
	Path      string `json:"path"`
	RiskScore int    `json:"risk_score"`
	Message   string `json:"message"`
}

func AnomalyDetection(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			risk := 0
			ip := r.RemoteAddr

			if r.ContentLength > int64(cfg.Anomaly.MaxBodySize) {
				risk += 5
			}

			ua := strings.ToLower(r.Header.Get("User-Agent"))
			for _, blocked := range cfg.Anomaly.BlockedUserAgent {
				if strings.Contains(ua, blocked) {
					risk += 3
				}
			}

			for _, header := range cfg.Anomaly.RequiredHeaders {
				if r.Header.Get(header) == "" {
					risk += 2
				}
			}

			entry := LogEntry{
				IP:        ip,
				Path:      r.URL.Path,
				RiskScore: risk,
				Message:   "request analyzed",
			}

			json.NewEncoder(os.Stdout).Encode(entry)

			next.ServeHTTP(w, r)
		})
	}
}
