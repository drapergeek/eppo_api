package eppo

import (
	"testing"
)

func TestNewClient_RequiresAPIKey(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when API key is empty")
		}
	}()
	NewClient("")
}

func TestNewClient_WithAPIKey(t *testing.T) {
	client := NewClient("test-api-key")
	if client == nil {
		t.Fatal("Expected non-nil client")
	}
	if client.apiKey != "test-api-key" {
		t.Errorf("Expected API key 'test-api-key', got '%s'", client.apiKey)
	}
}
