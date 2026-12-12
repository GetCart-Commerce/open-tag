// Package health exposes liveness and dependency-aware readiness handlers.
package health

import (
	"context"
	"net/http"
	"time"

	platformerrors "github.com/GetCart-Commerce/open-tag/internal/platform/errors"
)

type HealthChecker interface {
	Name() string
	Check(context.Context) error
}

type Registry struct {
	service string
	timeout time.Duration
	checks  []HealthChecker
}

func NewRegistry(service string, timeout time.Duration, checks ...HealthChecker) *Registry {
	return &Registry{service: service, timeout: timeout, checks: checks}
}

type response struct {
	Status  string            `json:"status"`
	Service string            `json:"service"`
	Checks  map[string]string `json:"checks,omitempty"`
}

func (r *Registry) Live(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	platformerrors.JSON(w, http.StatusOK, response{Status: "healthy", Service: r.service})
}

func (r *Registry) Ready(w http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), r.timeout)
	defer cancel()

	result := response{
		Status:  "healthy",
		Service: r.service,
		Checks:  make(map[string]string, len(r.checks)),
	}
	status := http.StatusOK
	for _, check := range r.checks {
		name := check.Name()
		result.Checks[name] = "healthy"
		if err := check.Check(ctx); err != nil || ctx.Err() != nil {
			result.Checks[name] = "unhealthy"
			result.Status = "unhealthy"
			status = http.StatusServiceUnavailable
		}
	}

	w.Header().Set("Cache-Control", "no-store")
	platformerrors.JSON(w, status, result)
}
