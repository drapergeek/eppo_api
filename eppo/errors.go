package eppo

import (
	"fmt"
)

// Error represents an error returned by the Eppo API
type Error struct {
	StatusCode int    // HTTP status code
	Message    string // Error message from API
	RequestID  string // Request ID for debugging
}

// Error implements the error interface
func (e *Error) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("Eppo API error (%d): %s [request_id: %s]",
			e.StatusCode, e.Message, e.RequestID)
	}
	return fmt.Sprintf("Eppo API error (%d): %s", e.StatusCode, e.Message)
}

// Is404 returns true if this is a 404 Not Found error
func (e *Error) Is404() bool {
	return e.StatusCode == 404
}

// Is403 returns true if this is a 403 Forbidden error (typically auth issues)
func (e *Error) Is403() bool {
	return e.StatusCode == 403
}

// Is400 returns true if this is a 400 Bad Request error
func (e *Error) Is400() bool {
	return e.StatusCode == 400
}

// Is500 returns true if this is a 500+ server error
func (e *Error) Is500() bool {
	return e.StatusCode >= 500
}

// newError creates an Error from HTTP response details
func newError(statusCode int, message string, requestID string) *Error {
	if message == "" {
		message = fmt.Sprintf("HTTP %d error", statusCode)
	}
	return &Error{
		StatusCode: statusCode,
		Message:    message,
		RequestID:  requestID,
	}
}
