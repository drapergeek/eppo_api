package eppo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnvironmentsService_List(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Eppo-Token") != "test-key" {
			t.Error("Missing API key")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": 1, "name": "Production", "is_production": true, "client_token_count": 5, "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z"}]`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	envs, err := client.Environments.List(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(envs) != 1 {
		t.Errorf("Expected 1 environment, got %d", len(envs))
	}

	if envs[0].Name != "Production" {
		t.Errorf("Expected name 'Production', got '%s'", envs[0].Name)
	}
}

func TestEnvironmentsService_Get(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": 1, "name": "Production", "is_production": true, "client_token_count": 5, "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z"}` ))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	env, err := client.Environments.Get(context.Background(), "1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if env.Id != 1 {
		t.Errorf("Expected ID 1, got %.0f", env.Id)
	}

	if env.Name != "Production" {
		t.Errorf("Expected name 'Production', got '%s'", env.Name)
	}
}
