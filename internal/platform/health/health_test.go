package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type dependency struct {
	name  string
	check func(context.Context) error
}

func (d dependency) Name() string                    { return d.name }
func (d dependency) Check(ctx context.Context) error { return d.check(ctx) }

func TestReadyReportsDependenciesAndRedactsErrors(t *testing.T) {
	reg := NewRegistry("api", time.Second,
		dependency{"postgres", func(context.Context) error { return nil }},
		dependency{"redis", func(context.Context) error { return errors.New("redis://user:secret@example.test") }},
	)
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	rec := httptest.NewRecorder()
	reg.Ready(rec, req)
	const want = `{"status":"unhealthy","service":"api","checks":{"postgres":"healthy","redis":"unhealthy"}}`
	if rec.Code != http.StatusServiceUnavailable || strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("readiness = %d %s", rec.Code, rec.Body)
	}

	rec = httptest.NewRecorder()
	reg.Live(rec, req)
	const live = `{"status":"healthy","service":"api"}`
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != live {
		t.Fatalf("liveness = %d %s", rec.Code, rec.Body)
	}
}

func TestReadyUsesBoundedContext(t *testing.T) {
	reg := NewRegistry("worker", 10*time.Millisecond,
		dependency{"nats", func(ctx context.Context) error {
			if _, ok := ctx.Deadline(); !ok {
				t.Fatal("health checker called without a deadline")
			}
			<-ctx.Done()
			return ctx.Err()
		}},
	)
	rec := httptest.NewRecorder()
	reg.Ready(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness = %d, want 503", rec.Code)
	}
}
