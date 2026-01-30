package middleware

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/rhousand/go-system-monitor/database"
)

type contextKey string

const UserContextKey contextKey = "user"

// BasicAuth middleware validates HTTP Basic Authentication
func BasicAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Parse Basic Auth header
		const prefix = "Basic "
		if !strings.HasPrefix(auth, prefix) {
			http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
			return
		}

		decoded, err := base64.StdEncoding.DecodeString(auth[len(prefix):])
		if err != nil {
			http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
			return
		}

		credentials := strings.SplitN(string(decoded), ":", 2)
		if len(credentials) != 2 {
			http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
			return
		}

		username, password := credentials[0], credentials[1]

		// Validate credentials
		// SECURITY: Always perform bcrypt comparison to prevent timing attacks
		user, err := database.GetUserByUsername(username)

		var isValid bool
		if err != nil {
			// User not found - perform dummy bcrypt check to maintain consistent timing
			database.ValidatePassword(database.GetDummyPasswordHash(), password)
			isValid = false
		} else {
			isValid = database.ValidatePassword(user.Password, password)
		}

		if !isValid {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// Add user to context
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// RequireAdmin middleware ensures the user is an admin
func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return BasicAuth(func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserContextKey).(*database.User)
		if !user.IsAdmin {
			http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetUserFromContext retrieves the user from the request context
func GetUserFromContext(r *http.Request) *database.User {
	if user, ok := r.Context().Value(UserContextKey).(*database.User); ok {
		return user
	}
	return nil
}

// SecurityHeaders adds security-related HTTP headers to responses
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent clickjacking attacks
		w.Header().Set("X-Frame-Options", "DENY")

		// Prevent MIME-sniffing attacks
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Enable browser XSS protection (legacy, but still useful for older browsers)
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		// Content Security Policy - restricts resource loading
		// Allow scripts from self and Chart.js CDN, styles from self (including inline for Chart.js)
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data:; "+
				"font-src 'self'; "+
				"connect-src 'self'; "+
				"frame-ancestors 'none'; "+
				"base-uri 'self'; "+
				"form-action 'self'")

		// Referrer Policy - control referrer information
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions Policy - control browser features
		w.Header().Set("Permissions-Policy",
			"geolocation=(), microphone=(), camera=(), payment=(), usb=()")

		// Strict-Transport-Security - only set when using HTTPS
		if r.TLS != nil {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		next.ServeHTTP(w, r)
	})
}
