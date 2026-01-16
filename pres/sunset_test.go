package pres

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSunset_WithTime(t *testing.T) {
	sunsetTime := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)
	middleware := Sunset(sunsetTime)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Check Sunset header
	sunset := rec.Header().Get("Sunset")
	expected := sunsetTime.Format(http.TimeFormat)
	if sunset != expected {
		t.Errorf("Sunset header = %q, want %q", sunset, expected)
	}

	// Check Deprecation header
	deprecation := rec.Header().Get("Deprecation")
	if deprecation != expected {
		t.Errorf("Deprecation header = %q, want %q", deprecation, expected)
	}

	// Response should still work normally
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "ok" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "ok")
	}
}

func TestSunset_ZeroTime(t *testing.T) {
	middleware := Sunset(time.Time{})

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should not set any headers with zero time
	if sunset := rec.Header().Get("Sunset"); sunset != "" {
		t.Errorf("Sunset header should not be set with zero time, got %q", sunset)
	}

	if deprecation := rec.Header().Get("Deprecation"); deprecation != "" {
		t.Errorf("Deprecation header should not be set with zero time, got %q", deprecation)
	}

	if link := rec.Header().Get("Link"); link != "" {
		t.Errorf("Link header should not be set with zero time, got %q", link)
	}
}

func TestSunset_WithSingleLink(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	link := `<https://api.example.com/v2>; rel="successor-version"`
	middleware := Sunset(sunsetTime, link)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Check Link header
	gotLink := rec.Header().Get("Link")
	if gotLink != link {
		t.Errorf("Link header = %q, want %q", gotLink, link)
	}
}

func TestSunset_WithMultipleLinks(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	links := []string{
		`<https://api.example.com/v2>; rel="successor-version"`,
		`<https://docs.example.com/migration>; rel="deprecation"`,
		`<https://status.example.com/sunset>; rel="alternate"`,
	}
	middleware := Sunset(sunsetTime, links...)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Check all Link headers
	gotLinks := rec.Header().Values("Link")
	if len(gotLinks) != len(links) {
		t.Fatalf("Link header count = %d, want %d", len(gotLinks), len(links))
	}

	for i, want := range links {
		if gotLinks[i] != want {
			t.Errorf("Link[%d] = %q, want %q", i, gotLinks[i], want)
		}
	}
}

func TestSunset_NoLinks(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	middleware := Sunset(sunsetTime)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Sunset and Deprecation should be set
	if rec.Header().Get("Sunset") == "" {
		t.Error("Sunset header should be set")
	}

	if rec.Header().Get("Deprecation") == "" {
		t.Error("Deprecation header should be set")
	}

	// No Link header
	if link := rec.Header().Get("Link"); link != "" {
		t.Errorf("Link header should not be set, got %q", link)
	}
}

func TestSunset_TimeFormat(t *testing.T) {
	// Test that the time format matches HTTP standard (RFC 1123)
	sunsetTime := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)
	middleware := Sunset(sunsetTime)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	sunset := rec.Header().Get("Sunset")

	// Parse the header to verify it's valid HTTP time format
	_, err := http.ParseTime(sunset)
	if err != nil {
		t.Errorf("Sunset header is not valid HTTP time format: %v", err)
	}

	// Verify the exact format (RFC 1123)
	expected := "Wed, 31 Dec 2025 23:59:59 GMT"
	if sunset != expected {
		t.Errorf("Sunset header = %q, want %q", sunset, expected)
	}
}

func TestSunset_DifferentTimes(t *testing.T) {
	tests := []struct {
		name       string
		sunsetTime time.Time
	}{
		{"past time", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"near future", time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)},
		{"far future", time.Date(2030, 12, 31, 23, 59, 59, 0, time.UTC)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := Sunset(tt.sunsetTime)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest("GET", "/test", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			sunset := rec.Header().Get("Sunset")
			if sunset == "" {
				t.Error("Sunset header should be set")
			}

			// Verify it can be parsed
			parsedTime, err := http.ParseTime(sunset)
			if err != nil {
				t.Errorf("Failed to parse Sunset header: %v", err)
			}

			// Verify the parsed time matches (using UTC for comparison)
			if parsedTime.UTC().Unix() != tt.sunsetTime.UTC().Unix() {
				t.Errorf("Parsed time = %v, want %v", parsedTime.UTC(), tt.sunsetTime.UTC())
			}
		})
	}
}

func TestSunset_ChainedMiddleware(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)

	outerMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Custom", "outer")
			next.ServeHTTP(w, r)
		})
	}

	sunsetMiddleware := Sunset(sunsetTime)

	handler := outerMiddleware(sunsetMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Both middleware should work
	if rec.Header().Get("X-Custom") != "outer" {
		t.Error("outer middleware should execute")
	}

	if rec.Header().Get("Sunset") == "" {
		t.Error("Sunset header should be set")
	}
}

func TestSunset_MultipleRequests(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	middleware := Sunset(sunsetTime)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Make multiple requests
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Header().Get("Sunset") == "" {
			t.Errorf("request %d: Sunset header should be set", i)
		}

		if rec.Header().Get("Deprecation") == "" {
			t.Errorf("request %d: Deprecation header should be set", i)
		}
	}
}

func TestSunset_HeadersBeforeResponse(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	middleware := Sunset(sunsetTime)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Headers set by middleware should be visible in handler
		sunset := w.Header().Get("Sunset")
		if sunset == "" {
			t.Error("Sunset header should be visible in handler")
		}

		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
}

func TestSunset_EmptyLinkArray(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	middleware := Sunset(sunsetTime, []string{}...)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Should still set Sunset and Deprecation
	if rec.Header().Get("Sunset") == "" {
		t.Error("Sunset header should be set")
	}

	// But no Link header
	if link := rec.Header().Get("Link"); link != "" {
		t.Errorf("Link header should not be set with empty links array, got %q", link)
	}
}

func TestSunset_SameTimeForBothHeaders(t *testing.T) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	middleware := Sunset(sunsetTime)

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	sunset := rec.Header().Get("Sunset")
	deprecation := rec.Header().Get("Deprecation")

	if sunset != deprecation {
		t.Errorf("Sunset and Deprecation should be the same: Sunset=%q, Deprecation=%q", sunset, deprecation)
	}
}

func BenchmarkSunset(b *testing.B) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	middleware := Sunset(sunsetTime)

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

func BenchmarkSunset_WithLinks(b *testing.B) {
	sunsetTime := time.Date(2025, 6, 30, 12, 0, 0, 0, time.UTC)
	links := []string{
		`<https://api.example.com/v2>; rel="successor-version"`,
		`<https://docs.example.com/migration>; rel="deprecation"`,
	}
	middleware := Sunset(sunsetTime, links...)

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
