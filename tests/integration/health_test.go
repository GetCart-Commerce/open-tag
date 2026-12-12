//go:build integration

// Package integration verifies the running platform through its HTTP interfaces.
package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const maxResponseBody = 64 << 10

var client = &http.Client{Timeout: 5 * time.Second}

type healthResponse struct {
	Status  string            `json:"status"`
	Service string            `json:"service"`
	Checks  map[string]string `json:"checks"`
}

type versionResponse struct {
	Service string `json:"service"`
	Version string `json:"version"`
}

type errorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Meta struct {
		RequestID string `json:"request_id"`
	} `json:"meta"`
}

type service struct {
	name     string
	envKey   string
	port     int
	required []string
}

var services = []service{
	{name: "api", envKey: "API", port: 8080, required: []string{"postgres", "redis"}},
	{name: "ingestion", envKey: "INGESTION", port: 8081, required: []string{"nats"}},
	{name: "worker", envKey: "WORKER", port: 8082, required: []string{"postgres", "nats"}},
	{name: "notification", envKey: "NOTIFICATION", port: 8083, required: []string{"nats"}},
}

func TestServiceHealth(t *testing.T) {
	for _, service := range services {
		t.Run(service.name, func(t *testing.T) {
			baseURL := origin(service)
			var live healthResponse
			getJSON(t, baseURL+"/health/live", http.StatusOK, &live)
			checkHealth(t, live, service.name, "healthy")

			var ready healthResponse
			if service.name == "api" && os.Getenv("OPEN_TAG_SMOKE_REDIS_DOWN") == "1" {
				getJSON(t, baseURL+"/health/ready", http.StatusServiceUnavailable, &ready)
				checkHealth(t, ready, service.name, "unhealthy")
				return
			}
			getJSON(t, baseURL+"/health/ready", http.StatusOK, &ready)
			checkHealth(t, ready, service.name, "healthy")
			for _, dep := range service.required {
				if value := ready.Checks[dep]; value != "healthy" {
					t.Errorf("expected %s to be healthy, got %q", dep, value)
				}
			}

			var version versionResponse
			getJSON(t, baseURL+"/version", http.StatusOK, &version)
			if version.Service != service.name || version.Version == "" {
				t.Errorf("unexpected build information: %+v", version)
			}
		})
	}
}

func TestMissingRouteUsesCommonError(t *testing.T) {
	var response errorResponse
	requestID := getJSON(t, origin(services[0])+"/missing", http.StatusNotFound, &response)
	if response.Error.Code != "NOT_FOUND" || response.Error.Message == "" {
		t.Errorf("unexpected error body: %+v", response.Error)
	}
	if response.Meta.RequestID != requestID {
		t.Errorf("error payload request ID %q differs from header %q", response.Meta.RequestID, requestID)
	}
}

func origin(service service) string {
	if value := os.Getenv("OPEN_TAG_SMOKE_" + service.envKey + "_URL"); value != "" {
		return strings.TrimRight(value, "/")
	}
	return fmt.Sprintf("http://127.0.0.1:%d", service.port)
}

func checkHealth(t *testing.T, got healthResponse, wantService, wantStatus string) {
	t.Helper()
	if got.Service != wantService || got.Status != wantStatus {
		t.Errorf("health = %+v, want service %q, status %q", got, wantService, wantStatus)
	}
}

func getJSON(t *testing.T, url string, want int, target any) string {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	t.Cleanup(func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	})

	if response.StatusCode != want {
		t.Fatalf("GET %s returned %d, want %d", url, response.StatusCode, want)
	}
	if contentType := response.Header.Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("GET %s returned Content-Type %q, want JSON", url, contentType)
	}
	id := response.Header.Get("X-Request-ID")
	if id == "" {
		t.Errorf("GET %s did not return an X-Request-ID", url)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBody)).Decode(target); err != nil {
		t.Fatalf("GET %s: decode response: %v", url, err)
	}
	return id
}
