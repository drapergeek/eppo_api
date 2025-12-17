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
		w.Write([]byte(`[{"id": 1, "key": "test-flag", "name": "Test Flag", "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z"}]`))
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

	if flags[0].Id != 1 {
		t.Errorf("Expected ID 1, got %.0f", flags[0].Id)
	}

	if flags[0].Key != "test-flag" {
		t.Errorf("Expected key 'test-flag', got '%s'", flags[0].Key)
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

	err := client.FeatureFlags.UpdateStatus(context.Background(), "1", "1", true)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
