package pres

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hupeh/h3"
)

func TestRecoverer(t *testing.T) {
	middleware := Recoverer()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("something went wrong")
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	// Should not panic
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	if rec.Body.String() == "" {
		t.Error("response body should contain error message")
	}
}

func TestRecoverer_NoPanic(t *testing.T) {
	middleware := Recoverer()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "success" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "success")
	}
}

func TestRecoverer_PanicWithError(t *testing.T) {
	middleware := Recoverer()

	testErr := errors.New("test error")
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(testErr)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	if rec.Body.String() == "" {
		t.Error("response body should contain error message")
	}
}

func TestRecoverer_PanicWithString(t *testing.T) {
	middleware := Recoverer()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("panic string")
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestRecoverer_PanicWithNonError(t *testing.T) {
	middleware := Recoverer()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(12345)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestRecoverer_ErrAbortHandler(t *testing.T) {
	middleware := Recoverer()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(http.ErrAbortHandler)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	defer func() {
		if r := recover(); r != http.ErrAbortHandler {
			t.Errorf("should re-panic http.ErrAbortHandler, got %v", r)
		}
	}()

	handler.ServeHTTP(rec, req)
}

func TestRecoverer_AfterResponseCommitted(t *testing.T) {
	middleware := Recoverer()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("partial response"))
		panic("panic after commit")
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	// Should not panic, but logs error
	handler.ServeHTTP(rec, req)

	// Status should remain OK since response was already committed
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "partial response" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "partial response")
	}
}

func TestRecoverWithConfig_CustomHandleError(t *testing.T) {
	called := false
	var capturedErr error

	config := RecoverConfig{
		HandleError: func(w http.ResponseWriter, r *http.Request, err error) {
			called = true
			capturedErr = err
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("custom error"))
		},
	}

	middleware := RecoverWithConfig(config)

	testErr := errors.New("test error")
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(testErr)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !called {
		t.Error("custom HandleError was not called")
	}

	if capturedErr != testErr {
		t.Errorf("captured error = %v, want %v", capturedErr, testErr)
	}

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	if rec.Body.String() != "custom error" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "custom error")
	}
}

func TestRecoverWithConfig_CustomSkipper(t *testing.T) {
	config := RecoverConfig{
		Skipper: func(r *http.Request) bool {
			return r.URL.Path == "/skip"
		},
	}

	middleware := RecoverWithConfig(config)

	t.Run("skip path", func(t *testing.T) {
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("should propagate")
		}))

		req := httptest.NewRequest("GET", "/skip", nil)
		rec := httptest.NewRecorder()

		defer func() {
			if r := recover(); r == nil {
				t.Error("panic should propagate when skipped")
			}
		}()

		handler.ServeHTTP(rec, req)
	})

	t.Run("normal path", func(t *testing.T) {
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panic("should recover")
		}))

		req := httptest.NewRequest("GET", "/normal", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestRecoverWithConfig_NilConfig(t *testing.T) {
	// Should use default config values
	config := RecoverConfig{}
	middleware := RecoverWithConfig(config)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestHandleRecoverError_WithResponse(t *testing.T) {
	t.Run("not committed", func(t *testing.T) {
		rec := httptest.NewRecorder()
		rw := h3.NewResponse(rec)
		req := httptest.NewRequest("GET", "/test", nil)

		handleRecoverError(rw, req, errors.New("test error"))

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("committed", func(t *testing.T) {
		rec := httptest.NewRecorder()
		rw := h3.NewResponse(rec)
		req := httptest.NewRequest("GET", "/test", nil)

		// Commit the response
		rw.WriteHeader(http.StatusOK)
		rw.Write([]byte("data"))

		// Should only log, not change status
		handleRecoverError(rw, req, errors.New("test error"))

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d (should not change)", rec.Code, http.StatusOK)
		}
	})
}

func TestHandleRecoverError_WithoutResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)

	handleRecoverError(rec, req, errors.New("test error"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestDefaultRecoverConfig(t *testing.T) {
	if DefaultRecoverConfig.Skipper == nil {
		t.Error("DefaultRecoverConfig.Skipper should not be nil")
	}

	if DefaultRecoverConfig.HandleError == nil {
		t.Error("DefaultRecoverConfig.HandleError should not be nil")
	}

	// Test default skipper returns false
	req := httptest.NewRequest("GET", "/test", nil)
	if DefaultRecoverConfig.Skipper(req) {
		t.Error("default skipper should return false")
	}
}

func TestRecoverer_ChainedMiddleware(t *testing.T) {
	middleware1 := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Middleware-1", "true")
			next.ServeHTTP(w, r)
		})
	}

	recoverer := Recoverer()

	handler := recoverer(middleware1(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Header().Get("X-Middleware-1") != "true" {
		t.Error("middleware should execute before panic")
	}

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestRecoverer_PanicTypes(t *testing.T) {
	tests := []struct {
		name      string
		panicVal  interface{}
		wantPanic bool
	}{
		{"string", "panic message", false},
		{"error", errors.New("error"), false},
		{"int", 42, false},
		{"nil", nil, false},
		{"struct", struct{ msg string }{"test"}, false},
		{"ErrAbortHandler", http.ErrAbortHandler, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := Recoverer()

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				panic(tt.panicVal)
			}))

			req := httptest.NewRequest("GET", "/test", nil)
			rec := httptest.NewRecorder()

			if tt.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Error("expected panic to propagate")
					}
				}()
			}

			handler.ServeHTTP(rec, req)

			if !tt.wantPanic && rec.Code != http.StatusInternalServerError {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
			}
		})
	}
}

func BenchmarkRecoverer(b *testing.B) {
	middleware := Recoverer()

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

func BenchmarkRecoverer_WithPanic(b *testing.B) {
	middleware := Recoverer()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(fmt.Errorf("test error"))
	}))

	req := httptest.NewRequest("GET", "/test", nil)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}
