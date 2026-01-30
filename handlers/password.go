package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/rhousand/go-system-monitor/database"
	"github.com/rhousand/go-system-monitor/middleware"
)

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

type AdminResetPasswordRequest struct {
	UserID      int    `json:"user_id"`
	NewPassword string `json:"new_password"`
}

// ChangePassword allows authenticated users to change their own password
func ChangePassword(w http.ResponseWriter, r *http.Request) {
	// Get authenticated user from context
	user := middleware.GetUserFromSessionContext(r)
	if user == nil {
		HandleError(w, NewAuthError("Unauthorized", "No user in session context"))
		return
	}

	// Parse request
	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, NewValidationError("Invalid request format", "Failed to decode change password request: "+err.Error()))
		return
	}

	// Validate all fields are provided
	if req.CurrentPassword == "" || req.NewPassword == "" || req.ConfirmPassword == "" {
		HandleError(w, NewValidationError("All fields are required", "Missing required field in change password request"))
		return
	}

	// Validate new password matches confirmation
	if req.NewPassword != req.ConfirmPassword {
		HandleError(w, NewValidationError("New passwords do not match", "Password confirmation mismatch"))
		return
	}

	// Verify current password is correct
	if !database.ValidatePassword(user.Password, req.CurrentPassword) {
		HandleError(w, NewAuthError("Current password is incorrect", "Invalid current password for user ID: "+string(rune(user.ID))))
		return
	}

	// Ensure new password is different from current
	if req.CurrentPassword == req.NewPassword {
		HandleError(w, NewValidationError("New password must be different from current password", "User attempted to set same password"))
		return
	}

	// Validate new password requirements
	if err := database.ValidatePasswordRequirements(req.NewPassword); err != nil {
		HandleError(w, NewValidationError("Password does not meet requirements", err.Error()))
		return
	}

	// Update password
	if err := database.UpdateUserPassword(user.ID, req.NewPassword); err != nil {
		HandleError(w, NewInternalError("Failed to update password in database", err))
		return
	}

	SendSuccessMessage(w, "Password changed successfully")
}

// AdminResetPassword allows admins to reset passwords for other users
func AdminResetPassword(w http.ResponseWriter, r *http.Request) {
	// Get authenticated admin from context (already validated by RequireSessionAdmin middleware)
	admin := middleware.GetUserFromSessionContext(r)
	if admin == nil {
		HandleError(w, NewAuthError("Unauthorized", "No admin in session context"))
		return
	}

	// Parse request
	var req AdminResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleError(w, NewValidationError("Invalid request format", "Failed to decode admin reset password request: "+err.Error()))
		return
	}

	// Validate required fields
	if req.UserID == 0 || req.NewPassword == "" {
		HandleError(w, NewValidationError("User ID and new password are required", "Missing required field in admin reset password request"))
		return
	}

	// Prevent admin from resetting their own password via this endpoint
	if req.UserID == admin.ID {
		HandleError(w, NewValidationError("Use change password to update your own password", "Admin attempted to reset own password"))
		return
	}

	// Verify target user exists
	targetUser, err := database.GetUserByID(req.UserID)
	if err != nil {
		HandleError(w, NewNotFoundError("User not found", "User ID not found: "+string(rune(req.UserID))))
		return
	}

	// Validate new password requirements
	if err := database.ValidatePasswordRequirements(req.NewPassword); err != nil {
		HandleError(w, NewValidationError("Password does not meet requirements", err.Error()))
		return
	}

	// Update password
	if err := database.UpdateUserPassword(req.UserID, req.NewPassword); err != nil {
		HandleError(w, NewInternalError("Failed to reset password in database", err))
		return
	}

	SendSuccessMessage(w, "Password reset successfully for user "+targetUser.Username)
}
