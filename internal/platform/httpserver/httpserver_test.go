package httpserver

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GetCart-Commerce/open-tag/internal/platform/config"
	"github.com/GetCart-Commerce/open-tag/internal/platform/health"
	"github.com/GetCart-Commerce/open-tag/internal/platform/telemetry"
)

func testServer(t *testing.T, environment string) http.Handler {
	t.Helper()
	cfg := config.Config{
		App:  config.AppConfig{Service: "api", Env: environment, Version: "0.1.0"},
		HTTP: config.HTTPConfig{MaxBodyBytes: 32, AllowedOrigins: []string{"https://dashboard.test"}},
	}
	observability, err := telemetry.Init(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return New(cfg, logger, health.NewRegistry("api", time.Second), observability).Handler
}

func TestInfrastructureEndpoints(t *testing.T) {
	server := testServer(t, "development")
	routes := map[string]string{
		"/health/live":  `{"status":"healthy","service":"api"}`,
		"/health/ready": `{"status":"healthy","service":"api"}`,
		"/version":      `{"service":"api","version":"0.1.0"}`,
	}
	for route, body := range routes {
		t.Run(route, func(t *testing.T) {
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, route, nil))
			if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != body {
				t.Fatalf("response = %d %s", rec.Code, rec.Body)
			}
			if got := rec.Header().Get("X-Request-ID"); !strings.HasPrefix(got, "req_") {
				t.Errorf("unexpected request ID %q", got)
			}
		})
	}

	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "open_tag_http_requests_total") {
		t.Fatalf("development metrics unavailable: %d", rec.Code)
	}
}

func TestErrorsAndRequestIDs(t *testing.T) {
	server := testServer(t, "production")
	cases := []struct {
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{http.MethodGet, "/nonexistent", "", http.StatusNotFound, "NOT_FOUND"},
		{http.MethodPost, "/version", "", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED"},
		{http.MethodPost, "/version", strings.Repeat("x", 33), http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE"},
		{http.MethodGet, "/metrics", "", http.StatusNotFound, "NOT_FOUND"},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path+" "+tc.code, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("X-Request-ID", "req-caller")
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if rec.Code == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != "GET, HEAD" {
				t.Errorf("unexpected Allow header %q", rec.Header().Get("Allow"))
			}
			var payload struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
				Meta struct {
					RequestID string `json:"request_id"`
				} `json:"meta"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
				t.Fatal(err)
			}
			if payload.Error.Code != tc.code || payload.Meta.RequestID != "req-caller" ||
				rec.Header().Get("X-Request-ID") != "req-caller" {
				t.Errorf("unexpected error payload: %#v", payload)
			}
		})
	}
}

func TestCORS(t *testing.T) {
	server := testServer(t, "development")
	for _, origin := range []string{"https://dashboard.test", "https://elsewhere.test"} {
		t.Run(origin, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "/health/live", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", http.MethodGet)
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)
			if origin == "https://dashboard.test" {
				if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != origin {
					t.Fatalf("allowed preflight did not succeed: %#v", rec.Result())
				}
			} else if rec.Code != http.StatusForbidden || rec.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatalf("untrusted preflight was not rejected: %#v", rec.Result())
			}
		})
	}
}
