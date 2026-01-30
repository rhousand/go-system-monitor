package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorClass represents different categories of errors
type ErrorClass string

const (
	ErrorClassValidation ErrorClass = "validation"
	ErrorClassAuth       ErrorClass = "auth"
	ErrorClassNotFound   ErrorClass = "not_found"
	ErrorClassInternal   ErrorClass = "internal"
	ErrorClassConflict   ErrorClass = "conflict"
)

// AppError represents an application error with both client-safe and internal details
type AppError struct {
	Class       ErrorClass // Category of error for logging/monitoring
	ClientMsg   string     // Safe message shown to client
	InternalMsg string     // Detailed message for server logs
	InternalErr error      // Original error (if any)
	HTTPStatus  int        // HTTP status code to return
}

// NewValidationError creates an error for invalid input
// clientMsg: Safe message to show the user
// internalMsg: Detailed context for logs
func NewValidationError(clientMsg, internalMsg string) *AppError {
	return &AppError{
		Class:       ErrorClassValidation,
		ClientMsg:   clientMsg,
		InternalMsg: internalMsg,
		HTTPStatus:  http.StatusBadRequest,
	}
}

// NewAuthError creates an error for authentication/authorization failures
func NewAuthError(clientMsg, internalMsg string) *AppError {
	return &AppError{
		Class:       ErrorClassAuth,
		ClientMsg:   clientMsg,
		InternalMsg: internalMsg,
		HTTPStatus:  http.StatusUnauthorized,
	}
}

// NewNotFoundError creates an error for missing resources
func NewNotFoundError(clientMsg, internalMsg string) *AppError {
	return &AppError{
		Class:       ErrorClassNotFound,
		ClientMsg:   clientMsg,
		InternalMsg: internalMsg,
		HTTPStatus:  http.StatusNotFound,
	}
}

// NewInternalError creates an error for internal server failures
// This masks all details from the client
func NewInternalError(internalMsg string, err error) *AppError {
	return &AppError{
		Class:       ErrorClassInternal,
		ClientMsg:   "An internal error occurred. Please try again later.",
		InternalMsg: internalMsg,
		InternalErr: err,
		HTTPStatus:  http.StatusInternalServerError,
	}
}

// NewConflictError creates an error for resource conflicts (e.g., duplicate username)
func NewConflictError(clientMsg, internalMsg string) *AppError {
	return &AppError{
		Class:       ErrorClassConflict,
		ClientMsg:   clientMsg,
		InternalMsg: internalMsg,
		HTTPStatus:  http.StatusConflict,
	}
}

// HandleError logs the internal error details and sends a safe message to the client
func HandleError(w http.ResponseWriter, appErr *AppError) {
	// Log internal details (never sent to client)
	if appErr.InternalErr != nil {
		log.Printf("[%s] %s: %v", appErr.Class, appErr.InternalMsg, appErr.InternalErr)
	} else {
		log.Printf("[%s] %s", appErr.Class, appErr.InternalMsg)
	}

	// Send safe message to client
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   appErr.ClientMsg,
	})
}

// SendSuccess sends a successful JSON response
func SendSuccess(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    data,
	})
}

// SendSuccessMessage sends a successful JSON response with just a message
func SendSuccessMessage(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": message,
	})
}
