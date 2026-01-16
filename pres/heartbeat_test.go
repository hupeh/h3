package pres

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeartbeat_GET(t *testing.T) {
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for heartbeat endpoint")
	}))

	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "." {
		t.Errorf("body = %q, want %q", rec.Body.String(), ".")
	}

	if rec.Header().Get("Content-Type") != "text/plain" {
		t.Errorf("Content-Type = %q, want %q", rec.Header().Get("Content-Type"), "text/plain")
	}
}

func TestHeartbeat_HEAD(t *testing.T) {
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for heartbeat endpoint")
	}))

	req := httptest.NewRequest("HEAD", "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Header().Get("Content-Type") != "text/plain" {
		t.Errorf("Content-Type = %q, want %q", rec.Header().Get("Content-Type"), "text/plain")
	}
}

func TestHeartbeat_POST(t *testing.T) {
	handlerCalled := false
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))

	req := httptest.NewRequest("POST", "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !handlerCalled {
		t.Error("handler should be called for POST request")
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}

	if rec.Body.String() != "created" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "created")
	}
}

func TestHeartbeat_DifferentPath(t *testing.T) {
	handlerCalled := false
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest("GET", "/api", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !handlerCalled {
		t.Error("handler should be called for different path")
	}

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "ok" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "ok")
	}
}

func TestHeartbeat_CaseInsensitive(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{"lowercase", "/health"},
		{"uppercase", "/HEALTH"},
		{"mixed case", "/HeAlTh"},
		{"title case", "/Health"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := Heartbeat("/health")

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("handler should not be called for heartbeat endpoint")
			}))

			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
			}

			if rec.Body.String() != "." {
				t.Errorf("body = %q, want %q", rec.Body.String(), ".")
			}
		})
	}
}

func TestHeartbeat_DifferentEndpoints(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		path     string
		want     bool // true if should match
	}{
		{"exact match /health", "/health", "/health", true},
		{"exact match /ping", "/ping", "/ping", true},
		{"exact match /healthz", "/healthz", "/healthz", true},
		{"no match different path", "/health", "/ping", false},
		{"no match prefix", "/health", "/healthcheck", false},
		{"no match suffix", "/health", "/api/health", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlerCalled := false
			middleware := Heartbeat(tt.endpoint)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlerCalled = true
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if tt.want {
				// Should match heartbeat
				if handlerCalled {
					t.Error("handler should not be called for heartbeat endpoint")
				}
				if rec.Body.String() != "." {
					t.Errorf("body = %q, want %q", rec.Body.String(), ".")
				}
			} else {
				// Should not match heartbeat
				if !handlerCalled {
					t.Error("handler should be called for non-heartbeat path")
				}
			}
		})
	}
}

func TestHeartbeat_AllMethods(t *testing.T) {
	tests := []struct {
		method      string
		shouldMatch bool
	}{
		{"GET", true},
		{"HEAD", true},
		{"POST", false},
		{"PUT", false},
		{"PATCH", false},
		{"DELETE", false},
		{"OPTIONS", false},
		{"CONNECT", false},
		{"TRACE", false},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			handlerCalled := false
			middleware := Heartbeat("/health")

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlerCalled = true
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(tt.method, "/health", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if tt.shouldMatch {
				if handlerCalled {
					t.Errorf("handler should not be called for %s request to heartbeat", tt.method)
				}
				if rec.Body.String() != "." {
					t.Errorf("body = %q, want %q for %s", rec.Body.String(), ".", tt.method)
				}
			} else {
				if !handlerCalled {
					t.Errorf("handler should be called for %s request", tt.method)
				}
			}
		})
	}
}

func TestHeartbeat_MultipleEndpoints(t *testing.T) {
	healthCalled := false
	pingCalled := false

	healthMiddleware := Heartbeat("/health")
	pingMiddleware := Heartbeat("/ping")

	handler := pingMiddleware(healthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("normal"))
	})))

	tests := []struct {
		path       string
		wantBody   string
		wantStatus int
	}{
		{"/health", ".", http.StatusOK},
		{"/ping", ".", http.StatusOK},
		{"/api", "normal", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}

			if rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}

	_ = healthCalled
	_ = pingCalled
}

func TestHeartbeat_WithQueryString(t *testing.T) {
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for heartbeat endpoint")
	}))

	// Path with query string - URL.Path is still "/health", so it matches
	req := httptest.NewRequest("GET", "/health?check=true", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should match heartbeat (URL.Path doesn't include query string)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "." {
		t.Errorf("body = %q, want %q", rec.Body.String(), ".")
	}
}

func TestHeartbeat_RootPath(t *testing.T) {
	middleware := Heartbeat("/")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for root heartbeat")
	}))

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "." {
		t.Errorf("body = %q, want %q", rec.Body.String(), ".")
	}
}

func TestHeartbeat_EmptyEndpoint(t *testing.T) {
	handlerCalled := false
	middleware := Heartbeat("")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
	}))

	// Empty endpoint should not match any path
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !handlerCalled {
		t.Error("handler should be called when endpoint is empty")
	}
}

func TestHeartbeat_ResponseHeaders(t *testing.T) {
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called")
	}))

	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Check all response characteristics
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if ct := rec.Header().Get("Content-Type"); ct != "text/plain" {
		t.Errorf("Content-Type = %q, want %q", ct, "text/plain")
	}

	if rec.Body.String() != "." {
		t.Errorf("body = %q, want %q", rec.Body.String(), ".")
	}

	if rec.Body.Len() != 1 {
		t.Errorf("body length = %d, want 1", rec.Body.Len())
	}
}

func TestHeartbeat_Integration(t *testing.T) {
	// Simulate real-world usage with middleware chain
	requestLoggerCalled := false

	loggerMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestLoggerCalled = true
			next.ServeHTTP(w, r)
		})
	}

	heartbeatMiddleware := Heartbeat("/health")

	handler := loggerMiddleware(heartbeatMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("api response"))
	})))

	t.Run("heartbeat request", func(t *testing.T) {
		requestLoggerCalled = false

		req := httptest.NewRequest("GET", "/health", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if !requestLoggerCalled {
			t.Error("logger middleware should be called")
		}

		if rec.Body.String() != "." {
			t.Errorf("body = %q, want %q", rec.Body.String(), ".")
		}
	})

	t.Run("normal request", func(t *testing.T) {
		requestLoggerCalled = false

		req := httptest.NewRequest("GET", "/api", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if !requestLoggerCalled {
			t.Error("logger middleware should be called")
		}

		if rec.Body.String() != "api response" {
			t.Errorf("body = %q, want %q", rec.Body.String(), "api response")
		}
	})
}

func BenchmarkHeartbeat_Match(b *testing.B) {
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/health", nil)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkHeartbeat_NoMatch(b *testing.B) {
	middleware := Heartbeat("/health")

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/api", nil)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}
