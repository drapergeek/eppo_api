package eppo

import (
	"testing"
)

func TestString(t *testing.T) {
	result := String("test")
	if result == nil {
		t.Fatal("Expected non-nil pointer")
	}
	if *result != "test" {
		t.Errorf("Expected 'test', got '%s'", *result)
	}
}

func TestInt(t *testing.T) {
	result := Int(42)
	if result == nil {
		t.Fatal("Expected non-nil pointer")
	}
	if *result != 42 {
		t.Errorf("Expected 42, got %d", *result)
	}
}

func TestBool(t *testing.T) {
	result := Bool(true)
	if result == nil {
		t.Fatal("Expected non-nil pointer")
	}
	if *result != true {
		t.Errorf("Expected true, got %v", *result)
	}
}

func TestStringValue(t *testing.T) {
	s := "test"
	if StringValue(&s) != "test" {
		t.Error("Expected 'test'")
	}
	if StringValue(nil) != "" {
		t.Error("Expected empty string for nil")
	}
}

func TestIntValue(t *testing.T) {
	i := 42
	if IntValue(&i) != 42 {
		t.Error("Expected 42")
	}
	if IntValue(nil) != 0 {
		t.Error("Expected 0 for nil")
	}
}

func TestBoolValue(t *testing.T) {
	b := true
	if BoolValue(&b) != true {
		t.Error("Expected true")
	}
	if BoolValue(nil) != false {
		t.Error("Expected false for nil")
	}
}
