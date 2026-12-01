package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"qr-generator/internal/middleware"
)

func TestRateLimiterAllowsTenUploadsPerWindow(t *testing.T) {
	limiter := middleware.NewRateLimiter(10, 15*time.Minute)
	for attempt := 1; attempt <= 10; attempt++ {
		if !limiter.Allow("192.0.2.1") {
			t.Fatalf("upload %d was unexpectedly rejected", attempt)
		}
	}
	if limiter.Allow("192.0.2.1") {
		t.Fatal("11th upload was unexpectedly allowed")
	}
	if !limiter.Allow("192.0.2.2") {
		t.Fatal("a different client was unexpectedly rejected")
	}
}

func TestClientIPUsesLastForwardedAddress(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/upload", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.1, 198.51.100.2")

	if got, want := middleware.ClientIP(req), "198.51.100.2"; got != want {
		t.Fatalf("ClientIP() = %q, want %q", got, want)
	}
}
