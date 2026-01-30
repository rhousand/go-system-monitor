package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"os"
)

// generateCSRFToken generates a cryptographically secure random CSRF token
func generateCSRFToken() (string, error) {
	bytes := make([]byte, 32) // 32 bytes = 256 bits
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// GenerateCSRFToken is exported for use in handlers (e.g., login)
func GenerateCSRFToken() (string, error) {
	return generateCSRFToken()
}

// SetCSRFCookie sets the CSRF token cookie (readable by JavaScript)
func SetCSRFCookie(w http.ResponseWriter, token string) {
	// Check if TLS is enabled via environment variable
	secure := os.Getenv("ENABLE_TLS") == "true"

	cookie := &http.Cookie{
		Name:     "csrf_token",
		Value:    token,
		Path:     "/",
		MaxAge:   3600,                    // 1 hour
		HttpOnly: false,                   // JavaScript needs to read this
		Secure:   secure,                  // Only send over HTTPS (if TLS enabled)
		SameSite: http.SameSiteStrictMode,     // CSRF protection
	}
	http.SetCookie(w, cookie)
}

// ClearCSRFCookie removes the CSRF token cookie
func ClearCSRFCookie(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:     "csrf_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: false,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, cookie)
}

// CSRFProtection middleware validates CSRF tokens for state-changing requests
func CSRFProtection(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip CSRF check for safe methods (GET, HEAD, OPTIONS)
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// Skip CSRF check for login endpoint (no session exists yet)
		if r.URL.Path == "/api/login" {
			next.ServeHTTP(w, r)
			return
		}

		// Extract CSRF token from header
		headerToken := r.Header.Get("X-CSRF-Token")
		if headerToken == "" {
			http.Error(w, "CSRF token missing", http.StatusForbidden)
			return
		}

		// Extract CSRF token from cookie
		cookie, err := r.Cookie("csrf_token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "CSRF token missing", http.StatusForbidden)
			return
		}

		// Compare tokens using constant-time comparison (prevent timing attacks)
		if subtle.ConstantTimeCompare([]byte(headerToken), []byte(cookie.Value)) != 1 {
			http.Error(w, "CSRF token mismatch", http.StatusForbidden)
			return
		}

		// CSRF check passed
		next.ServeHTTP(w, r)
	})
}
