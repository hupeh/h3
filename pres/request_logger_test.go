package pres

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hupeh/h3"
)

func TestRequestLogger(t *testing.T) {
	var loggedStatus int
	var loggedMethod, loggedPath string
	var loggedDuration time.Duration

	config := RequestLoggerConfig{
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			loggedMethod = r.Method
			loggedPath = r.URL.Path
			loggedDuration = time.Since(start)
			if rw, ok := w.(h3.Response); ok {
				loggedStatus = rw.Status()
			}
		},
	}

	middleware := RequestLoggerWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if loggedMethod != "GET" {
		t.Errorf("logged method = %q, want %q", loggedMethod, "GET")
	}

	if loggedPath != "/test" {
		t.Errorf("logged path = %q, want %q", loggedPath, "/test")
	}

	if loggedStatus != http.StatusOK {
		t.Errorf("logged status = %d, want %d", loggedStatus, http.StatusOK)
	}

	if loggedDuration < 10*time.Millisecond {
		t.Errorf("logged duration = %v, should be at least 10ms", loggedDuration)
	}
}

func TestRequestLogger_DefaultConfig(t *testing.T) {
	middleware := RequestLogger()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))

	req := httptest.NewRequest("POST", "/users", nil)
	rec := httptest.NewRecorder()

	// Should not panic with default config
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
}

func TestRequestLogger_CustomNow(t *testing.T) {
	fixedTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	var capturedStart time.Time

	config := RequestLoggerConfig{
		Now: func() time.Time {
			return fixedTime
		},
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			capturedStart = start
		},
	}

	middleware := RequestLoggerWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !capturedStart.Equal(fixedTime) {
		t.Errorf("start time = %v, want %v", capturedStart, fixedTime)
	}
}

func TestRequestLogger_ResponseWrapping(t *testing.T) {
	var wrappedType string

	config := RequestLoggerConfig{
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			if _, ok := w.(h3.Response); ok {
				wrappedType = "*h3.Response"
			} else {
				wrappedType = "other"
			}
		},
	}

	middleware := RequestLoggerWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if wrappedType != "*h3.Response" {
		t.Errorf("wrapped type = %q, want %q", wrappedType, "*h3.Response")
	}
}

func TestRequestLogger_DifferentStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{"OK", http.StatusOK},
		{"Created", http.StatusCreated},
		{"BadRequest", http.StatusBadRequest},
		{"NotFound", http.StatusNotFound},
		{"InternalServerError", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var loggedStatus int

			config := RequestLoggerConfig{
				LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
					if rw, ok := w.(h3.Response); ok {
						loggedStatus = rw.Status()
					}
				},
			}

			middleware := RequestLoggerWithConfig(config)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			}))

			req := httptest.NewRequest("GET", "/test", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if loggedStatus != tt.statusCode {
				t.Errorf("logged status = %d, want %d", loggedStatus, tt.statusCode)
			}
		})
	}
}

func TestRequestLogger_DifferentMethods(t *testing.T) {
	tests := []struct {
		method string
	}{
		{"GET"},
		{"POST"},
		{"PUT"},
		{"PATCH"},
		{"DELETE"},
		{"HEAD"},
		{"OPTIONS"},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			var loggedMethod string

			config := RequestLoggerConfig{
				Skiper: func(r *http.Request) bool {
					return false // Don't skip any requests
				},
				LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
					loggedMethod = r.Method
				},
			}

			middleware := RequestLoggerWithConfig(config)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(tt.method, "/test", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if loggedMethod != tt.method {
				t.Errorf("logged method = %q, want %q", loggedMethod, tt.method)
			}
		})
	}
}

func TestRequestLogger_WithoutResponseWrite(t *testing.T) {
	var loggedStatus int

	config := RequestLoggerConfig{
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			if rw, ok := w.(h3.Response); ok {
				loggedStatus = rw.Status()
			}
		},
	}

	middleware := RequestLoggerWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Don't write anything
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should default to 200 OK
	if loggedStatus != http.StatusOK {
		t.Errorf("logged status = %d, want %d", loggedStatus, http.StatusOK)
	}
}

func TestRequestLogger_ImplicitStatus(t *testing.T) {
	var loggedStatus int

	config := RequestLoggerConfig{
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			if rw, ok := w.(h3.Response); ok {
				loggedStatus = rw.Status()
			}
		},
	}

	middleware := RequestLoggerWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Write without calling WriteHeader
		_, _ = w.Write([]byte("data"))
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should be 200 OK (implicit)
	if loggedStatus != http.StatusOK {
		t.Errorf("logged status = %d, want %d", loggedStatus, http.StatusOK)
	}
}

func TestRequestLogger_ChainedMiddleware(t *testing.T) {
	var logCalled bool

	loggerConfig := RequestLoggerConfig{
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			logCalled = true
		},
	}

	logger := RequestLoggerWithConfig(loggerConfig)

	middleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Custom", "value")
			next.ServeHTTP(w, r)
		})
	}

	handler := logger(middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !logCalled {
		t.Error("log function was not called")
	}

	if rec.Header().Get("X-Custom") != "value" {
		t.Error("middleware should execute")
	}
}

func TestRequestLogger_DurationTracking(t *testing.T) {
	var capturedDuration time.Duration

	config := RequestLoggerConfig{
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			capturedDuration = time.Since(start)
		},
	}

	middleware := RequestLoggerWithConfig(config)

	sleepDuration := 20 * time.Millisecond
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(sleepDuration)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if capturedDuration < sleepDuration {
		t.Errorf("captured duration = %v, should be at least %v", capturedDuration, sleepDuration)
	}
}

func TestRequestLogger_PathTracking(t *testing.T) {
	tests := []struct {
		path string
	}{
		{"/"},
		{"/users"},
		{"/users/123"},
		{"/api/v1/posts"},
		{"/search?q=test"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			var loggedPath string

			config := RequestLoggerConfig{
				LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
					loggedPath = r.URL.Path
				},
			}

			middleware := RequestLoggerWithConfig(config)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest("GET", tt.path, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			// URL.Path doesn't include query string
			expectedPath := tt.path
			if idx := len(tt.path); idx > 0 {
				for i, c := range tt.path {
					if c == '?' {
						expectedPath = tt.path[:i]
						break
					}
				}
			}

			if loggedPath != expectedPath {
				t.Errorf("logged path = %q, want %q", loggedPath, expectedPath)
			}
		})
	}
}

func TestRequestLoggerConfig_NilFields(t *testing.T) {
	// All nil fields should use defaults
	config := RequestLoggerConfig{}
	middleware := RequestLoggerWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	// Should not panic
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestDefaultRequestLoggerConfig(t *testing.T) {
	if DefaultRequestLoggerConfig.Now == nil {
		t.Error("DefaultRequestLoggerConfig.Now should not be nil")
	}

	if DefaultRequestLoggerConfig.LogFunc == nil {
		t.Error("DefaultRequestLoggerConfig.LogFunc should not be nil")
	}

	if DefaultRequestLoggerConfig.Skiper == nil {
		t.Error("DefaultRequestLoggerConfig.Skiper should not be nil")
	}

	// Test default skipper with OPTIONS
	req := httptest.NewRequest("OPTIONS", "/test", nil)
	if !DefaultRequestLoggerConfig.Skiper(req) {
		t.Error("default skipper should skip OPTIONS requests")
	}

	// Test default skipper with GET
	req2 := httptest.NewRequest("GET", "/test", nil)
	if DefaultRequestLoggerConfig.Skiper(req2) {
		t.Error("default skipper should not skip GET requests")
	}
}

func TestRequestLogger_Skipper(t *testing.T) {
	var logCalled bool

	config := RequestLoggerConfig{
		Skiper: func(r *http.Request) bool {
			return r.Method == http.MethodOptions
		},
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			logCalled = true
		},
	}

	middleware := RequestLoggerWithConfig(config)

	t.Run("skip OPTIONS", func(t *testing.T) {
		logCalled = false

		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest("OPTIONS", "/test", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if logCalled {
			t.Error("log should be skipped for OPTIONS")
		}
	})

	t.Run("log GET", func(t *testing.T) {
		logCalled = false

		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest("GET", "/test", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if !logCalled {
			t.Error("log should be called for GET")
		}
	})
}

func BenchmarkRequestLogger(b *testing.B) {
	config := RequestLoggerConfig{
		LogFunc: func(w http.ResponseWriter, r *http.Request, start time.Time) {
			// Minimal logging
		},
	}

	middleware := RequestLoggerWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
