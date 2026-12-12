// Package httpserver builds the common HTTP router and server configuration.
package httpserver

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/GetCart-Commerce/open-tag/internal/platform/config"
	platformerrors "github.com/GetCart-Commerce/open-tag/internal/platform/errors"
	"github.com/GetCart-Commerce/open-tag/internal/platform/health"
	"github.com/GetCart-Commerce/open-tag/internal/platform/middleware"
	"github.com/GetCart-Commerce/open-tag/internal/platform/telemetry"
)

func New(cfg config.Config, logger *slog.Logger, health *health.Registry, telemetry *telemetry.Telemetry) *http.Server {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(telemetry.Observe(logger))
	router.Use(middleware.Recover(logger))
	router.Use(middleware.CORS(cfg.HTTP.AllowedOrigins))
	router.Use(middleware.LimitBody(cfg.HTTP.MaxBodyBytes))
	router.Use(chimiddleware.GetHead)

	router.Get("/health/live", health.Live)
	router.Get("/health/ready", health.Ready)
	router.Get("/version", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		platformerrors.JSON(w, http.StatusOK, struct {
			Service string `json:"service"`
			Version string `json:"version"`
		}{Service: cfg.App.Service, Version: cfg.App.Version})
	})

	local := cfg.App.Env == "development" || cfg.App.Env == "test"
	if local && cfg.Telemetry.MetricsPort == 0 {
		router.Method(http.MethodGet, "/metrics", telemetry.Handler())
	}

	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		platformerrors.Write(w, http.StatusNotFound, platformerrors.AppError{
			Code: "NOT_FOUND", Message: "The requested route does not exist.",
		})
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		var allowed []string
		for _, method := range []string{
			http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch,
			http.MethodDelete, http.MethodOptions, http.MethodConnect, http.MethodTrace,
		} {
			if router.Match(chi.NewRouteContext(), method, r.URL.Path) ||
				(method == http.MethodHead && router.Match(chi.NewRouteContext(), http.MethodGet, r.URL.Path)) {
				allowed = append(allowed, method)
			}
		}
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		platformerrors.Write(w, http.StatusMethodNotAllowed, platformerrors.AppError{
			Code: "METHOD_NOT_ALLOWED", Message: "The method is not allowed for this route.",
		})
	})

	return &http.Server{
		Addr:              cfg.HTTP.Address(),
		Handler:           router,
		ReadHeaderTimeout: min(5*time.Second, cfg.HTTP.ReadTimeout),
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		MaxHeaderBytes:    16 << 10,
	}
}
