package eppo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExperimentsService_List(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify auth header
		if r.Header.Get("X-Eppo-Token") != "test-key" {
			t.Error("Missing or incorrect API key header")
		}

		// Verify endpoint
		if r.URL.Path != "/experiments" {
			t.Errorf("Expected /experiments, got %s", r.URL.Path)
		}

		// Return mock response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": "exp-1", "name": "Test Experiment"}]`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	experiments, err := client.Experiments.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(experiments) != 1 {
		t.Errorf("Expected 1 experiment, got %d", len(experiments))
	}
}
