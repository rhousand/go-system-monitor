package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/rhousand/go-system-monitor/database"
	"github.com/rhousand/go-system-monitor/middleware"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	User      *User  `json:"user,omitempty"`
	CSRFToken string `json:"csrf_token,omitempty"`
}

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}

// Login handles user login with session creation
func Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, NewValidationError("Invalid request", "Failed to decode login request: "+err.Error()))
		return
	}

	// Validate credentials
	// SECURITY: Always perform bcrypt comparison to prevent timing attacks
	user, err := database.GetUserByUsername(req.Username)

	var isValid bool
	if err != nil {
		// User not found - perform dummy bcrypt check to maintain consistent timing
		database.ValidatePassword(database.GetDummyPasswordHash(), req.Password)
		isValid = false
	} else {
		// Check if account is locked BEFORE validating password
		isLocked, timeRemaining := database.IsAccountLocked(user)
		if isLocked {
			minutesLeft := int(timeRemaining.Minutes()) + 1 // Round up
			HandleError(w, NewAuthError(
				fmt.Sprintf("Account locked due to multiple failed login attempts. Try again in %d minutes or contact an administrator.", minutesLeft),
				fmt.Sprintf("Login attempt on locked account: %s from IP: %s", user.Username, getClientIP(r)),
			))
			return
		}

		isValid = database.ValidatePassword(user.Password, req.Password)
	}

	if !isValid {
		// Track failed login attempt
		if user != nil {
			database.RecordFailedLogin(user.ID)

			// Reload user to get updated failed_login_count
			user, _ = database.GetUserByID(user.ID)

			// Check if should lock account now
			if user.FailedLoginCount >= database.MaxFailedLoginAttempts {
				lockoutUntil := time.Now().Add(database.LockoutDuration)
				database.LockAccount(user.ID, lockoutUntil)

				log.Printf("Account locked: %s (failed attempts: %d) from IP: %s",
					user.Username, user.FailedLoginCount, getClientIP(r))
			}
		}

		HandleError(w, NewAuthError("Invalid credentials", "Login failed for username: "+req.Username))
		return
	}

	// Reset failed login count on successful login
	database.ResetFailedLoginCount(user.ID)

	// Extract client IP and User-Agent for session tracking
	ipAddress := getClientIP(r)
	userAgent := r.UserAgent()

	// Create session
	session, err := database.CreateSession(user.ID, ipAddress, userAgent)
	if err != nil {
		HandleError(w, NewInternalError("Failed to create session", err))
		return
	}

	// Generate CSRF token
	csrfToken, err := middleware.GenerateCSRFToken()
	if err != nil {
		HandleError(w, NewInternalError("Failed to generate CSRF token", err))
		return
	}

	// Set session cookie (HttpOnly, Secure, SameSite=Strict)
	middleware.SetSessionCookie(w, session.Token, 3600) // 1 hour

	// Set CSRF cookie (NOT HttpOnly, so JavaScript can read it)
	middleware.SetCSRFCookie(w, csrfToken)

	// Return success with user info and CSRF token
	respondJSON(w, http.StatusOK, LoginResponse{
		Success:   true,
		Message:   "Login successful",
		CSRFToken: csrfToken,
		User: &User{
			ID:       user.ID,
			Username: user.Username,
			IsAdmin:  user.IsAdmin,
		},
	})
}

// Logout handles user logout by destroying the session
func Logout(w http.ResponseWriter, r *http.Request) {
	// Extract session token from cookie
	cookie, err := r.Cookie("session_token")
	if err == nil && cookie.Value != "" {
		// Delete session from database
		if err := database.DeleteSession(cookie.Value); err != nil {
			log.Printf("Error deleting session: %v", err)
		}
	}

	// Clear cookies
	middleware.ClearSessionCookie(w)
	middleware.ClearCSRFCookie(w)

	SendSuccessMessage(w, "Logout successful")
}

// GetCurrentUser returns the currently authenticated user's info and a fresh CSRF token
// Used for session verification on page load
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by SessionAuth middleware)
	user := middleware.GetUserFromSessionContext(r)
	if user == nil {
		HandleError(w, NewAuthError("Unauthorized", "No user in session context"))
		return
	}

	// Generate fresh CSRF token
	csrfToken, err := middleware.GenerateCSRFToken()
	if err != nil {
		HandleError(w, NewInternalError("Failed to generate CSRF token", err))
		return
	}

	// Update CSRF cookie
	middleware.SetCSRFCookie(w, csrfToken)

	// Return user info and CSRF token
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"csrf_token": csrfToken,
		"user": &User{
			ID:       user.ID,
			Username: user.Username,
			IsAdmin:  user.IsAdmin,
		},
	})
}

// getClientIP extracts the client IP address from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (proxy/load balancer)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	return r.RemoteAddr
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
