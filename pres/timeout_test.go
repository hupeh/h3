package pres

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTimeout_NoTimeout(t *testing.T) {
	middleware := Timeout(100 * time.Millisecond)

	handlerCalled := false
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		time.Sleep(10 * time.Millisecond) // Fast response
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !handlerCalled {
		t.Error("handler should be called")
	}

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "success" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "success")
	}
}

func TestTimeout_WithTimeout(t *testing.T) {
	middleware := Timeout(50 * time.Millisecond)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handler that respects context cancellation
		select {
		case <-time.After(200 * time.Millisecond):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("should not reach here"))
		case <-r.Context().Done():
			// Context cancelled, don't write response
			return
		}
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should timeout - status written by defer
	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusGatewayTimeout)
	}
}

func TestTimeout_ContextCancellation(t *testing.T) {
	middleware := Timeout(50 * time.Millisecond)

	contextCancelled := false
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(200 * time.Millisecond):
			t.Error("should not reach here")
		case <-r.Context().Done():
			contextCancelled = true
			if r.Context().Err() != context.DeadlineExceeded {
				t.Errorf("context error = %v, want DeadlineExceeded", r.Context().Err())
			}
		}
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !contextCancelled {
		t.Error("context should be cancelled")
	}
}

func TestTimeout_ResponseAlreadyCommitted(t *testing.T) {
	middleware := Timeout(50 * time.Millisecond)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Write response before timeout
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("started"))

		// Then wait for timeout
		time.Sleep(100 * time.Millisecond)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Status should remain OK because response was already committed
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d (response committed before timeout)", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "started" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "started")
	}
}

func TestTimeout_ContextPropagation(t *testing.T) {
	middleware := Timeout(100 * time.Millisecond)

	var capturedCtx context.Context
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedCtx = r.Context()
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedCtx == nil {
		t.Fatal("context should be propagated")
	}

	// Context should have a deadline
	if _, ok := capturedCtx.Deadline(); !ok {
		t.Error("context should have a deadline")
	}
}

func TestTimeout_ZeroTimeout(t *testing.T) {
	middleware := Timeout(0)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// With zero timeout, context is immediately cancelled
		select {
		case <-r.Context().Done():
			// Expected
		default:
			t.Error("context should be cancelled immediately with zero timeout")
		}
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusGatewayTimeout)
	}
}

func TestTimeout_NegativeTimeout(t *testing.T) {
	middleware := Timeout(-1 * time.Second)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// With negative timeout, context is immediately cancelled
		if r.Context().Err() == nil {
			t.Error("context should be cancelled with negative timeout")
		}
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusGatewayTimeout)
	}
}

func TestTimeout_DifferentDurations(t *testing.T) {
	tests := []struct {
		name           string
		timeout        time.Duration
		handlerSleep   time.Duration
		expectedStatus int
	}{
		{"very short timeout", 10 * time.Millisecond, 50 * time.Millisecond, http.StatusGatewayTimeout},
		{"timeout not reached", 100 * time.Millisecond, 10 * time.Millisecond, http.StatusOK},
		{"long timeout", 1 * time.Second, 10 * time.Millisecond, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := Timeout(tt.timeout)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-time.After(tt.handlerSleep):
					w.WriteHeader(http.StatusOK)
				case <-r.Context().Done():
					// Timeout occurred
					return
				}
			}))

			req := httptest.NewRequest("GET", "/test", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.expectedStatus)
			}
		})
	}
}

func TestTimeout_ContextDeadline(t *testing.T) {
	timeout := 100 * time.Millisecond
	middleware := Timeout(timeout)

	var deadline time.Time
	var hasDeadline bool

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deadline, hasDeadline = r.Context().Deadline()
		w.WriteHeader(http.StatusOK)
	}))

	start := time.Now()
	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !hasDeadline {
		t.Fatal("context should have a deadline")
	}

	expectedDeadline := start.Add(timeout)
	diff := deadline.Sub(expectedDeadline).Abs()

	// Allow small difference due to timing
	if diff > 10*time.Millisecond {
		t.Errorf("deadline difference too large: %v", diff)
	}
}

func TestTimeout_MultipleRequests(t *testing.T) {
	middleware := Timeout(50 * time.Millisecond)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Each request should have independent timeout
		time.Sleep(30 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))

	// Send multiple requests
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("request %d: status = %d, want %d", i, rec.Code, http.StatusOK)
		}
	}
}

func TestTimeout_WithParentContext(t *testing.T) {
	middleware := Timeout(100 * time.Millisecond)

	// Create request with parent context that has a value
	parentCtx := context.WithValue(context.Background(), "key", "value") //nolint:staticcheck // SA1029: test code
	req := httptest.NewRequest("GET", "/test", nil)
	req = req.WithContext(parentCtx)

	var capturedValue string
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Should still be able to access parent context values
		if v := r.Context().Value("key"); v != nil {
			capturedValue = v.(string)
		}
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if capturedValue != "value" {
		t.Errorf("parent context value = %q, want %q", capturedValue, "value")
	}
}

func TestTimeout_ChainedMiddleware(t *testing.T) {
	timeoutMiddleware := Timeout(100 * time.Millisecond)

	outerCalled := false
	outerMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			outerCalled = true
			next.ServeHTTP(w, r)
		})
	}

	handler := outerMiddleware(timeoutMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !outerCalled {
		t.Error("outer middleware should be called")
	}

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestTimeout_HandlerRespectsCancellation(t *testing.T) {
	middleware := Timeout(30 * time.Millisecond)

	cleanupCalled := false
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			cleanupCalled = true
		}()

		select {
		case <-time.After(100 * time.Millisecond):
			_, _ = w.Write([]byte("too slow"))
		case <-r.Context().Done():
			// Respect cancellation
			return
		}
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !cleanupCalled {
		t.Error("handler cleanup should be called")
	}

	if rec.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusGatewayTimeout)
	}
}

func TestTimeout_ContextError(t *testing.T) {
	middleware := Timeout(30 * time.Millisecond)

	var ctxErr error
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
		ctxErr = r.Context().Err()
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if ctxErr != context.DeadlineExceeded {
		t.Errorf("context error = %v, want %v", ctxErr, context.DeadlineExceeded)
	}
}

func BenchmarkTimeout_NoTimeout(b *testing.B) {
	middleware := Timeout(1 * time.Second)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)

	b.ReportAllocs()

	for b.Loop() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkTimeout_WithShortDelay(b *testing.B) {
	middleware := Timeout(100 * time.Millisecond)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}
