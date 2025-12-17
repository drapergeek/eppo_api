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
		w.Write([]byte(`[{"id": "env-1", "name": "Production", "isProduction": true}]`))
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
}

func TestEnvironmentsService_Get(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "env-1", "name": "Production", "isProduction": true}`))
	}))
	defer server.Close()

	client := NewClient("test-key", WithBaseURL(server.URL))

	env, err := client.Environments.Get(context.Background(), "env-1")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if env.Id != "env-1" {
		t.Errorf("Expected ID 'env-1', got '%s'", env.Id)
	}
}
