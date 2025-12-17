package eppo

import (
	"errors"
	"testing"
)

func TestError_Error(t *testing.T) {
	err := &Error{
		StatusCode: 404,
		Message:    "Experiment not found",
		RequestID:  "req-123",
	}

	expected := "Eppo API error (404): Experiment not found [request_id: req-123]"
	if err.Error() != expected {
		t.Errorf("Expected '%s', got '%s'", expected, err.Error())
	}
}

func TestError_Is404(t *testing.T) {
	err := &Error{StatusCode: 404}
	if !err.Is404() {
		t.Error("Expected Is404() to return true")
	}

	err = &Error{StatusCode: 403}
	if err.Is404() {
		t.Error("Expected Is404() to return false for 403")
	}
}

func TestError_Is403(t *testing.T) {
	err := &Error{StatusCode: 403}
	if !err.Is403() {
		t.Error("Expected Is403() to return true")
	}
}

func TestError_As(t *testing.T) {
	err := &Error{StatusCode: 500, Message: "Internal error"}

	var eppoErr *Error
	if !errors.As(err, &eppoErr) {
		t.Error("Expected errors.As to work with Error type")
	}
	if eppoErr.StatusCode != 500 {
		t.Errorf("Expected status code 500, got %d", eppoErr.StatusCode)
	}
}
