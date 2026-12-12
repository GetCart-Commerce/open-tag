// Package config loads process configuration from the environment.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App       AppConfig
	HTTP      HTTPConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	NATS      NATSConfig
	Telemetry TelemetryConfig
}

type AppConfig struct {
	Service  string
	Env      string
	Version  string
	LogLevel string
}

type HTTPConfig struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	HealthTimeout   time.Duration
	MaxBodyBytes    int64
	AllowedOrigins  []string
}

func (c HTTPConfig) Address() string {
	return net.JoinHostPort("", strconv.Itoa(c.Port))
}

type DatabaseConfig struct{ URL string }
type RedisConfig struct{ URL string }
type NATSConfig struct{ URL string }

type TelemetryConfig struct {
	MetricsPort  int
	OTLPEndpoint string
}

// Requirements describes the infrastructure a process uses.
type Requirements struct {
	Database bool
	Redis    bool
	NATS     bool
}

func Load(service string, defaultPort int, required Requirements) (Config, error) {
	return load(os.Getenv, service, defaultPort, required)
}

func load(getenv func(string) string, service string, defaultPort int, required Requirements) (Config, error) {
	env := envReader{getenv: getenv}
	cfg := Config{
		App: AppConfig{
			Service:  service,
			Env:      env.value("APP_ENV", "development"),
			Version:  env.value("APP_VERSION", "0.1.0"),
			LogLevel: strings.ToLower(env.value("LOG_LEVEL", "info")),
		},
		HTTP: HTTPConfig{
			Port:            env.integer("HTTP_PORT", defaultPort, 1, 65535),
			ReadTimeout:     env.duration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    env.duration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:     env.duration("HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout: env.duration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
			HealthTimeout:   env.duration("HEALTH_TIMEOUT", 2*time.Second),
			MaxBodyBytes:    int64(env.integer("HTTP_MAX_BODY_BYTES", 1<<20, 1, 64<<20)),
			AllowedOrigins:  env.origins(),
		},
		Database: DatabaseConfig{URL: env.required("DATABASE_URL", required.Database)},
		Redis:    RedisConfig{URL: env.required("REDIS_URL", required.Redis)},
		NATS:     NATSConfig{URL: env.required("NATS_URL", required.NATS)},
		Telemetry: TelemetryConfig{
			MetricsPort:  env.integer("METRICS_PORT", 0, 0, 65535),
			OTLPEndpoint: env.value("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		},
	}
	if env.err != nil {
		return Config{}, env.err
	}
	switch cfg.App.Env {
	case "development", "test", "staging", "production":
	default:
		return Config{}, fmt.Errorf("APP_ENV must be development, test, staging or production")
	}
	switch cfg.App.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error")
	}
	if cfg.Telemetry.MetricsPort == cfg.HTTP.Port {
		return Config{}, fmt.Errorf("METRICS_PORT must differ from HTTP_PORT")
	}
	if cfg.Telemetry.OTLPEndpoint != "" {
		endpoint, err := url.Parse(cfg.Telemetry.OTLPEndpoint)
		if err != nil || endpoint.Hostname() == "" || endpoint.User != nil ||
			endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" ||
			(endpoint.Scheme != "http" && endpoint.Scheme != "https") {
			return Config{}, fmt.Errorf("OTEL_EXPORTER_OTLP_ENDPOINT must be an HTTP(S) base URL")
		}
	}
	return cfg, nil
}

type envReader struct {
	getenv func(string) string
	err    error
}

func (e *envReader) record(err error) {
	if e.err == nil {
		e.err = err
	}
}

func (e *envReader) value(key, fallback string) string {
	if value := strings.TrimSpace(e.getenv(key)); value != "" {
		return value
	}
	return fallback
}

func (e *envReader) required(key string, required bool) string {
	value := e.value(key, "")
	if required && value == "" {
		e.record(fmt.Errorf("%s is required", key))
	}
	return value
}

func (e *envReader) integer(key string, fallback, min, max int) int {
	value := e.value(key, "")
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < min || n > max {
		e.record(fmt.Errorf("%s must be an integer from %d to %d", key, min, max))
	}
	return n
}

func (e *envReader) duration(key string, fallback time.Duration) time.Duration {
	value := e.value(key, "")
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		e.record(fmt.Errorf("%s must be a positive Go duration", key))
	}
	return duration
}

func (e *envReader) origins() []string {
	value := e.value("CORS_ALLOWED_ORIGINS", "")
	if value == "" {
		return nil
	}
	origins := strings.Split(value, ",")
	for i, origin := range origins {
		origin = strings.TrimSpace(origin)
		u, err := url.Parse(origin)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RequestURI() != "/" ||
			u.Path != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
			e.record(fmt.Errorf("CORS_ALLOWED_ORIGINS must contain comma-separated HTTP(S) origins"))
			return nil
		}
		origins[i] = origin
	}
	return origins
}
