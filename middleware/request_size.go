package middleware

import (
	"net/http"
)

// RequestSizeLimit creates a middleware that limits request body size
// maxBytes specifies the maximum allowed request body size in bytes
// Returns 413 Payload Too Large if the request exceeds the limit
func RequestSizeLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Wrap the request body with MaxBytesReader
			// This prevents clients from sending arbitrarily large requests
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

			next.ServeHTTP(w, r)
		})
	}
}
