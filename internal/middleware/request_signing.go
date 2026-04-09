package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
)

var secretKey = []byte("signing-secret")

func VerifySignature(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		signature := r.Header.Get("X-Signature")
		body := []byte(r.URL.RawQuery)

		mac := hmac.New(sha256.New, secretKey)
		mac.Write(body)

		expected := hex.EncodeToString(mac.Sum(nil))

		if signature != expected {
			http.Error(w, "Invalid signature", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}