package config

import (
	"strings"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	cfg, err := load(func(string) string { return "" }, "api", 8080, Requirements{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App != (AppConfig{Service: "api", Env: "development", Version: "0.1.0", LogLevel: "info"}) {
		t.Errorf("unexpected app config: %#v", cfg.App)
	}
	if cfg.HTTP.Port != 8080 || cfg.HTTP.ReadTimeout != 10*time.Second || cfg.HTTP.MaxBodyBytes != 1<<20 {
		t.Errorf("unexpected HTTP config: %#v", cfg.HTTP)
	}
}

func TestLoadRequiredAndOverrides(t *testing.T) {
	env := map[string]string{
		"APP_ENV":               "staging",
		"LOG_LEVEL":             "DEBUG",
		"APP_VERSION":           "1.2.3",
		"HTTP_PORT":             "8001",
		"METRICS_PORT":          "9001",
		"HTTP_SHUTDOWN_TIMEOUT": "4s",
		"DATABASE_URL":          "postgresql://example/db",
		"REDIS_URL":             "redis://example",
		"NATS_URL":              "nats://example",
		"CORS_ALLOWED_ORIGINS":  "https://dashboard.example, http://localhost:3000",
	}
	cfg, err := load(func(key string) string { return env[key] }, "worker", 8082,
		Requirements{Database: true, Redis: true, NATS: true})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Env != "staging" || cfg.App.LogLevel != "debug" || cfg.App.Version != "1.2.3" ||
		cfg.HTTP.Address() != ":8001" || cfg.Telemetry.MetricsPort != 9001 ||
		cfg.HTTP.ShutdownTimeout != 4*time.Second || len(cfg.HTTP.AllowedOrigins) != 2 {
		t.Errorf("config overrides were not applied: %#v", cfg)
	}
}

func TestInvalidValues(t *testing.T) {
	tests := []struct {
		key      string
		value    string
		required Requirements
	}{
		{key: "DATABASE_URL", required: Requirements{Database: true}},
		{key: "REDIS_URL", required: Requirements{Redis: true}},
		{key: "NATS_URL", required: Requirements{NATS: true}},
		{key: "HTTP_PORT", value: "0"},
		{key: "HTTP_WRITE_TIMEOUT", value: "-2s"},
		{key: "HTTP_MAX_BODY_BYTES", value: "999999999"},
		{key: "APP_ENV", value: "unknown"},
		{key: "LOG_LEVEL", value: "verbose"},
		{key: "CORS_ALLOWED_ORIGINS", value: "https://example.com/path"},
		{key: "OTEL_EXPORTER_OTLP_ENDPOINT", value: "https://user:secret@example.com"},
		{key: "METRICS_PORT", value: "8080"},
	}
	for _, test := range tests {
		t.Run(test.key, func(t *testing.T) {
			_, err := load(func(key string) string {
				if key == test.key {
					return test.value
				}
				return ""
			}, "api", 8080, test.required)
			if err == nil || !strings.Contains(err.Error(), test.key) {
				t.Fatalf("expected actionable error for %s, got %v", test.key, err)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatal("configuration error leaked user input")
			}
		})
	}
}
