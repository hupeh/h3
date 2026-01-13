package pres

import (
	"net/http"
	"testing"
)

func TestContextKey_String(t *testing.T) {
	tests := []struct {
		name string
		key  contextKey
		want string
	}{
		{"empty name", contextKey{""}, "contextKey{name:}"},
		{"simple name", contextKey{"test"}, "contextKey{name:test}"},
		{"complex name", contextKey{"request_id"}, "contextKey{name:request_id}"},
		{"with spaces", contextKey{"my key"}, "contextKey{name:my key}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.key.String()
			if got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultSkipper(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"GET request", "GET", "/test"},
		{"POST request", "POST", "/test"},
		{"PUT request", "PUT", "/test"},
		{"DELETE request", "DELETE", "/test"},
		{"OPTIONS request", "OPTIONS", "/test"},
		{"HEAD request", "HEAD", "/test"},
		{"PATCH request", "PATCH", "/test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, tt.path, nil)
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			result := DefaultSkipper(req)
			if result {
				t.Error("DefaultSkipper should always return false")
			}
		})
	}
}

func TestDefaultSkipper_AlwaysFalse(t *testing.T) {
	// DefaultSkipper should always return false
	req, _ := http.NewRequest("GET", "/test", nil)
	result := DefaultSkipper(req)

	if result != false {
		t.Error("DefaultSkipper should always return false")
	}
}

func TestContextKey_Uniqueness(t *testing.T) {
	key1 := contextKey{"test"}
	key2 := contextKey{"test"}
	key3 := contextKey{"other"}

	// Same name should produce same string
	if key1.String() != key2.String() {
		t.Errorf("keys with same name should have same string: %q vs %q", key1.String(), key2.String())
	}

	// Different name should produce different string
	if key1.String() == key3.String() {
		t.Errorf("keys with different names should have different strings: %q vs %q", key1.String(), key3.String())
	}
}

func TestContextKey_AsMapKey(t *testing.T) {
	// Verify contextKey can be used as map key
	m := make(map[contextKey]string)

	key1 := contextKey{"one"}
	key2 := contextKey{"two"}

	m[key1] = "value1"
	m[key2] = "value2"

	if m[key1] != "value1" {
		t.Errorf("map[key1] = %q, want %q", m[key1], "value1")
	}

	if m[key2] != "value2" {
		t.Errorf("map[key2] = %q, want %q", m[key2], "value2")
	}

	if len(m) != 2 {
		t.Errorf("map length = %d, want 2", len(m))
	}
}

func TestContextKey_ZeroValue(t *testing.T) {
	var key contextKey

	got := key.String()
	want := "contextKey{name:}"

	if got != want {
		t.Errorf("zero value String() = %q, want %q", got, want)
	}
}

func BenchmarkContextKey_String(b *testing.B) {
	key := contextKey{"test_key"}

	b.ReportAllocs()

	for b.Loop() {
		_ = key.String()
	}
}

func BenchmarkDefaultSkipper(b *testing.B) {
	req, _ := http.NewRequest("GET", "/test", nil)

	b.ReportAllocs()

	for b.Loop() {
		_ = DefaultSkipper(req)
	}
}
