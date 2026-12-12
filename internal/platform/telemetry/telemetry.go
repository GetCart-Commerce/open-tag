// Package telemetry configures Prometheus metrics and optional OTLP tracing.
package telemetry

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/GetCart-Commerce/open-tag/internal/platform/config"
	"github.com/GetCart-Commerce/open-tag/internal/platform/health"
	"github.com/GetCart-Commerce/open-tag/internal/platform/middleware"
)

type Telemetry struct {
	Registry  *prometheus.Registry
	metrics   *prometheus.CounterVec
	durations *prometheus.HistogramVec
	readiness *prometheus.GaugeVec
	tracer    trace.Tracer
	provider  *sdktrace.TracerProvider
}

func Init(ctx context.Context, cfg config.Config) (*Telemetry, error) {
	reg := prometheus.NewRegistry()
	metrics := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "open_tag_http_requests_total",
		Help: "Completed HTTP requests.",
	}, []string{"method", "route", "status"})
	durations := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "open_tag_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})
	readiness := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "open_tag_dependency_up",
		Help: "Result of the last readiness check for each dependency (1 healthy, 0 unhealthy).",
	}, []string{"dependency"})
	start := time.Now()
	uptime := prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "open_tag_uptime_seconds",
		Help: "Time since service startup in seconds.",
	}, func() float64 { return time.Since(start).Seconds() })
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		metrics, durations, readiness, uptime)

	t := &Telemetry{Registry: reg, metrics: metrics, durations: durations, readiness: readiness}
	provider := trace.TracerProvider(noop.NewTracerProvider())
	if cfg.Telemetry.OTLPEndpoint != "" {
		endpoint := strings.TrimRight(cfg.Telemetry.OTLPEndpoint, "/") + "/v1/traces"
		exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint))
		if err != nil {
			return nil, err
		}
		t.provider = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(exporter),
			sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(0.1))),
			sdktrace.WithResource(resource.NewSchemaless(
				attribute.String("service.name", cfg.App.Service),
				attribute.String("service.version", cfg.App.Version),
				attribute.String("deployment.environment.name", cfg.App.Env),
			)),
		)
		provider = t.provider
	}
	t.tracer = provider.Tracer("github.com/GetCart-Commerce/open-tag/http")
	return t, nil
}

func (t *Telemetry) Shutdown(ctx context.Context) error {
	if t.provider == nil {
		return nil
	}
	return t.provider.Shutdown(ctx)
}

func (t *Telemetry) Handler() http.Handler {
	return promhttp.HandlerFor(t.Registry, promhttp.HandlerOpts{})
}

type trackedCheck struct {
	health.HealthChecker
	gauge prometheus.Gauge
}

func (c trackedCheck) Check(ctx context.Context) error {
	err := c.HealthChecker.Check(ctx)
	if err == nil && ctx.Err() == nil {
		c.gauge.Set(1)
	} else {
		c.gauge.Set(0)
	}
	return err
}

func (t *Telemetry) TrackDependency(check health.HealthChecker) health.HealthChecker {
	return trackedCheck{HealthChecker: check, gauge: t.readiness.WithLabelValues(check.Name())}
}

func (t *Telemetry) TrackPool(pool *pgxpool.Pool) {
	for _, metric := range []struct {
		name string
		help string
		read func(*pgxpool.Stat) int32
	}{
		{"open_tag_postgres_pool_connections", "Current connections in the PostgreSQL pool.", (*pgxpool.Stat).TotalConns},
		{"open_tag_postgres_pool_acquired_connections", "PostgreSQL pool connections currently checked out.", (*pgxpool.Stat).AcquiredConns},
		{"open_tag_postgres_pool_max_connections", "Configured PostgreSQL pool connection limit.", (*pgxpool.Stat).MaxConns},
	} {
		t.Registry.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: metric.name,
			Help: metric.help,
		}, func() float64 { return float64(metric.read(pool.Stat())) }))
	}
}

func (t *Telemetry) Observe(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			wrapped := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			method := boundedMethod(r.Method)
			ctx := propagation.TraceContext{}.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
			ctx, span := t.tracer.Start(ctx, method, trace.WithSpanKind(trace.SpanKindServer))
			defer span.End()
			defer func() {
				var route string
				if routing := chi.RouteContext(ctx); routing != nil {
					route = routing.RoutePattern()
				}
				if route == "" {
					route = "unmatched"
				}
				status := wrapped.Status()
				if status == 0 {
					status = http.StatusOK
				}
				duration := time.Since(start)
				t.metrics.WithLabelValues(method, route, strconv.Itoa(status)).Inc()
				t.durations.WithLabelValues(method, route).Observe(duration.Seconds())
				span.SetName(method + " " + route)
				span.SetAttributes(
					attribute.String("http.request.method", method),
					attribute.String("http.route", route),
					attribute.Int("http.response.status_code", status),
				)
				if status >= 500 {
					span.SetStatus(codes.Error, "")
				}
				fields := []any{
					"request_id", middleware.ID(ctx),
					"method", method,
					"path", route,
					"status", status,
					"duration_ms", float64(duration) / float64(time.Millisecond),
				}
				if id := span.SpanContext().TraceID(); id.IsValid() {
					fields = append(fields, "trace_id", id.String())
				}
				if route == "/health/live" || route == "/health/ready" || route == "/metrics" {
					logger.DebugContext(ctx, "request completed", fields...)
					return
				}
				logger.InfoContext(ctx, "request completed", fields...)
			}()
			next.ServeHTTP(wrapped, r.WithContext(ctx))
		})
	}
}

func boundedMethod(method string) string {
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "CONNECT", "TRACE":
		return method
	default:
		return "_OTHER"
	}
}
