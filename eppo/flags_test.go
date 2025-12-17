package eppo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFeatureFlagsService_List(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Eppo-Token") != "test-key" {
			t.Error("Missing API key")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": "flag-1", "key": "test-flag"}]`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	flags, err := client.FeatureFlags.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(flags) != 1 {
		t.Errorf("Expected 1 flag, got %d", len(flags))
	}
}

func TestFeatureFlagsService_UpdateStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("Expected PUT, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	err := client.FeatureFlags.UpdateStatus(context.Background(), "flag-1", "env-1", true)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
