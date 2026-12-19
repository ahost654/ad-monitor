package httpapi

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"adtrafficmonitor/internal/config"
)

func TestHealthLiveAndSecurityHeaders(t *testing.T) {
	handler := New(nil, config.Config{CORSOrigins: []string{"https://example.com"}}, slog.Default())
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing expected security headers: %+v", rec.Header())
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Fatalf("expected strict CORS header, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestClientIPSupportsIPv4AndIPv6(t *testing.T) {
	reqV6 := httptest.NewRequest(http.MethodGet, "/", nil)
	reqV6.RemoteAddr = "[2001:4860:4860::8888]:44321"
	if got := clientIP(reqV6, false); got != "2001:4860:4860::8888" {
		t.Fatalf("expected IPv6 extraction, got %q", got)
	}

	reqProxy := httptest.NewRequest(http.MethodGet, "/", nil)
	reqProxy.RemoteAddr = "127.0.0.1:5000"
	reqProxy.Header.Set("X-Forwarded-For", "2a00:1450:4001::1, 10.0.0.2")
	if got := clientIP(reqProxy, true); got != "2a00:1450:4001::1" {
		t.Fatalf("expected first trusted forwarded IPv6, got %q", got)
	}
}

func TestUnauthenticatedAdminRoutesBlockedDirectly(t *testing.T) {
	handler := New(nil, config.Config{}, slog.Default())
	for _, path := range []string{
		"/api/v1/admin/overview",
		"/api/v1/admin/security/rules",
		"/api/v1/admin/security/events",
		"/api/v1/admin/support/tickets",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "unauthenticated") {
			t.Fatalf("%s: expected 401 unauthenticated, got %d %s", path, rec.Code, rec.Body.String())
		}
	}
}
