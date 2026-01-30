package middleware

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/rhousand/go-system-monitor/database"
)

// setUserInContext adds a user to the context
func setUserInContext(ctx context.Context, user *database.User) context.Context {
	return context.WithValue(ctx, UserContextKey, user)
}

// SessionAuth middleware validates session-based authentication via cookies
func SessionAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract session token from cookie
		cookie, err := r.Cookie("session_token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Look up session in database
		session, err := database.GetSessionByToken(cookie.Value)
		if err != nil {
			if err == sql.ErrNoRows {
				// Session not found
				ClearSessionCookie(w)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			// Database error
			log.Printf("Error retrieving session: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Validate session
		now := time.Now()

		// Check if session is revoked
		if session.Revoked {
			ClearSessionCookie(w)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check if session has exceeded absolute timeout
		if now.After(session.ExpiresAt) {
			ClearSessionCookie(w)
			database.DeleteSession(cookie.Value)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Check if session has exceeded inactivity timeout
		inactivityCutoff := now.Add(-database.SessionInactivityTimeout)
		if session.LastActivity.Before(inactivityCutoff) {
			ClearSessionCookie(w)
			database.DeleteSession(cookie.Value)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Update last activity (sliding window)
		if err := database.UpdateSessionActivity(cookie.Value); err != nil {
			log.Printf("Error updating session activity: %v", err)
			// Don't fail the request if we can't update activity
		}

		// Load user
		user, err := database.GetUserByID(session.UserID)
		if err != nil {
			log.Printf("Error loading user for session: %v", err)
			ClearSessionCookie(w)
			database.DeleteSession(cookie.Value)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Add user to context
		ctx := r.Context()
		ctx = setUserInContext(ctx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireSessionAdmin middleware ensures the user is an admin (wraps SessionAuth)
func RequireSessionAdmin(next http.Handler) http.Handler {
	return SessionAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUserFromSessionContext(r)
		if user == nil || !user.IsAdmin {
			http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// GetUserFromSessionContext retrieves the user from the request context
func GetUserFromSessionContext(r *http.Request) *database.User {
	if user, ok := r.Context().Value(UserContextKey).(*database.User); ok {
		return user
	}
	return nil
}

// SetSessionCookie sets the session cookie with secure flags
func SetSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	// Check if TLS is enabled via environment variable
	secure := os.Getenv("ENABLE_TLS") == "true"

	cookie := &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,               // Prevent JavaScript access (XSS protection)
		Secure:   secure,             // Only send over HTTPS (if TLS enabled)
		SameSite: http.SameSiteStrictMode, // CSRF protection
	}
	http.SetCookie(w, cookie)
}

// ClearSessionCookie removes the session cookie
func ClearSessionCookie(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, cookie)
}
