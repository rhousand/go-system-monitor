package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/rhousand/go-system-monitor/database"
	"github.com/rhousand/go-system-monitor/middleware"

	"github.com/gorilla/mux"
)

type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// GetUsers returns all users (admin only)
func GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := database.GetAllUsers()
	if err != nil {
		HandleError(w, NewInternalError("Failed to retrieve users from database", err))
		return
	}

	SendSuccess(w, users)
}

// CreateUser creates a new user (admin only)
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, NewValidationError("Invalid request format", "Failed to decode create user request: "+err.Error()))
		return
	}

	// Validate input
	if req.Username == "" || req.Password == "" {
		HandleError(w, NewValidationError("Username and password are required", "Empty username or password in create user request"))
		return
	}

	// Validate password requirements
	if err := database.ValidatePasswordRequirements(req.Password); err != nil {
		HandleError(w, NewValidationError("Password does not meet requirements", err.Error()))
		return
	}

	// Create user
	err := database.CreateUser(req.Username, req.Password, req.IsAdmin)
	if err != nil {
		// Check if it's a duplicate username error
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			HandleError(w, NewConflictError("Username already exists", "Duplicate username: "+req.Username))
		} else {
			HandleError(w, NewInternalError("Failed to create user in database", err))
		}
		return
	}

	SendSuccessMessage(w, "User created successfully")
}

// DeleteUser deletes a user (admin only)
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		HandleError(w, NewValidationError("Invalid user ID", "Failed to parse user ID: "+vars["id"]))
		return
	}

	err = database.DeleteUser(userID)
	if err != nil {
		HandleError(w, NewInternalError("Failed to delete user from database", err))
		return
	}

	SendSuccessMessage(w, "User deleted successfully")
}

// UnlockUser removes account lockout (admin only)
func UnlockUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID, err := strconv.Atoi(vars["id"])
	if err != nil {
		HandleError(w, NewValidationError("Invalid user ID", "Failed to parse user ID: "+vars["id"]))
		return
	}

	// Get user info for logging
	user, err := database.GetUserByID(userID)
	if err != nil {
		HandleError(w, NewNotFoundError("User not found", "User ID not found: "+strconv.Itoa(userID)))
		return
	}

	// Unlock the account
	err = database.UnlockAccount(userID)
	if err != nil {
		HandleError(w, NewInternalError("Failed to unlock account", err))
		return
	}

	// Log the unlock action
	admin := middleware.GetUserFromSessionContext(r)
	log.Printf("Account unlocked: %s by admin: %s", user.Username, admin.Username)

	SendSuccessMessage(w, fmt.Sprintf("Account unlocked successfully for user: %s", user.Username))
}

// GetLockedUsers returns all currently locked accounts (admin only)
func GetLockedUsers(w http.ResponseWriter, r *http.Request) {
	users, err := database.GetLockedUsers()
	if err != nil {
		HandleError(w, NewInternalError("Failed to retrieve locked users", err))
		return
	}

	SendSuccess(w, users)
}
