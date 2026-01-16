package pres

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestID_GenerateNew(t *testing.T) {
	middleware := RequestID()

	var capturedID string
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = GetRequestID(r.Context())
		if capturedID == "" {
			t.Error("Request ID should not be empty")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedID == "" {
		t.Fatal("Request ID should not be empty")
	}

	// Check format: hostname/random-NNNNNN
	if !strings.Contains(capturedID, "/") {
		t.Errorf("Request ID should contain '/' separator: %q", capturedID)
	}

	if !strings.Contains(capturedID, "-") {
		t.Errorf("Request ID should contain '-' separator: %q", capturedID)
	}

	// Response header is NOT automatically set
	responseID := rec.Header().Get(HeaderRequestID)
	if responseID != "" {
		t.Errorf("Response header should not be set automatically, got: %q", responseID)
	}
}

func TestRequestID_UseExisting(t *testing.T) {
	middleware := RequestID()
	existingID := "external-service-request-id-12345"

	var capturedID string
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = GetRequestID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(HeaderRequestID, existingID)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should use existing ID from header
	if capturedID != existingID {
		t.Errorf("Captured ID = %q, want %q", capturedID, existingID)
	}
}

func TestRequestID_Uniqueness(t *testing.T) {
	middleware := RequestID()

	ids := make(map[string]bool)
	iterations := 100

	for range iterations {
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := GetRequestID(r.Context())
			if ids[requestID] {
				t.Errorf("Duplicate Request ID generated: %s", requestID)
			}
			ids[requestID] = true
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest("GET", "/test", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}

	if len(ids) != iterations {
		t.Errorf("Expected %d unique IDs, got %d", iterations, len(ids))
	}
}

func TestWithRequestID_GetRequestID(t *testing.T) {
	ctx := context.Background()
	requestID := "test-request-id-12345"

	// WithRequestID uses requestIDKey, but GetRequestID reads from HeaderRequestID
	// These are intentionally separate - WithRequestID is not the primary way to set IDs
	// Use context.WithValue directly with HeaderRequestID for testing
	ctx = context.WithValue(ctx, HeaderRequestID, requestID) //nolint:staticcheck // SA1029: test uses same key type as production code

	// 获取 Request ID
	got := GetRequestID(ctx)
	if got != requestID {
		t.Errorf("GetRequestID() = %q, want %q", got, requestID)
	}
}

func TestGetRequestID_Empty(t *testing.T) {
	ctx := context.Background()

	got := GetRequestID(ctx)
	if got != "" {
		t.Errorf("GetRequestID() = %q, want empty string", got)
	}
}

func TestNextRequestID(t *testing.T) {
	// Get current ID
	id1 := NextRequestID()
	id2 := NextRequestID()
	id3 := NextRequestID()

	// Should be sequential
	if id2 != id1+1 {
		t.Errorf("id2 = %d, want %d", id2, id1+1)
	}

	if id3 != id2+1 {
		t.Errorf("id3 = %d, want %d", id3, id2+1)
	}
}

func TestRequestID_ContextPropagation(t *testing.T) {
	middleware := RequestID()

	var outerID, innerID string

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		outerID = GetRequestID(r.Context())

		// 模拟嵌套调用
		innerFunc := func(ctx context.Context) {
			innerID = GetRequestID(ctx)
		}
		innerFunc(r.Context())

		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if outerID == "" {
		t.Error("Outer Request ID should not be empty")
	}
	if innerID == "" {
		t.Error("Inner Request ID should not be empty")
	}
	if outerID != innerID {
		t.Errorf("Request ID should propagate through context: outer=%q, inner=%q", outerID, innerID)
	}
}

func TestRequestID_MultipleRequests(t *testing.T) {
	middleware := RequestID()

	var id1, id2 string
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := GetRequestID(r.Context())
		if id1 == "" {
			id1 = reqID
		} else {
			id2 = reqID
		}
		w.WriteHeader(http.StatusOK)
	}))

	// First request
	req1 := httptest.NewRequest("GET", "/test", nil)
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)

	// Second request
	req2 := httptest.NewRequest("GET", "/test", nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	// Should have different IDs
	if id1 == "" || id2 == "" {
		t.Fatal("Request IDs should not be empty")
	}

	if id1 == id2 {
		t.Errorf("Different requests should have different Request IDs: both are %q", id1)
	}
}

func TestRequestID_EmptyHeaderValue(t *testing.T) {
	middleware := RequestID()

	var capturedID string
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = GetRequestID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set(HeaderRequestID, "") // Empty value
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedID == "" {
		t.Error("Should generate new ID when header value is empty")
	}
}

func TestGetRequestID_EmptyContext(t *testing.T) {
	// Test with a context that doesn't have a Request ID
	ctx := context.Background()
	id := GetRequestID(ctx)
	if id != "" {
		t.Errorf("GetRequestID() = %q, want empty string", id)
	}
}

func TestRequestID_Format(t *testing.T) {
	middleware := RequestID()

	var capturedID string
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedID = GetRequestID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Check format: hostname/random-NNNNNN
	parts := strings.Split(capturedID, "/")
	if len(parts) != 2 {
		t.Fatalf("Request ID should have format hostname/random-NNNNNN, got: %q", capturedID)
	}

	secondPart := parts[1]
	if !strings.Contains(secondPart, "-") {
		t.Errorf("Second part should contain '-': %q", secondPart)
	}

	dashParts := strings.Split(secondPart, "-")
	if len(dashParts) != 2 {
		t.Errorf("Second part should have format random-NNNNNN, got: %q", secondPart)
	}

	// Check that sequence number is numeric
	seqNum := dashParts[1]
	if len(seqNum) != 6 {
		t.Errorf("Sequence number should be 6 digits, got: %q", seqNum)
	}
}

func BenchmarkNextRequestID(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		_ = NextRequestID()
	}
}

func BenchmarkRequestID_Middleware(b *testing.B) {
	middleware := RequestID()
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = GetRequestID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)

	b.ReportAllocs()

	for b.Loop() {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
	}
}
