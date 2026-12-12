// Package lifecycle starts the backend process and drains it on shutdown.
package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/GetCart-Commerce/open-tag/internal/platform/cache"
	"github.com/GetCart-Commerce/open-tag/internal/platform/config"
	"github.com/GetCart-Commerce/open-tag/internal/platform/database"
	"github.com/GetCart-Commerce/open-tag/internal/platform/health"
	"github.com/GetCart-Commerce/open-tag/internal/platform/httpserver"
	"github.com/GetCart-Commerce/open-tag/internal/platform/logging"
	"github.com/GetCart-Commerce/open-tag/internal/platform/messaging"
	"github.com/GetCart-Commerce/open-tag/internal/platform/telemetry"
)

type connection interface {
	health.HealthChecker
	Close() error
}

func Main(service string, port int, requirements config.Requirements) {
	if err := runMain(service, port, requirements); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("service stopped", "service", service, "error", err.Error())
		os.Exit(1)
	}
}

func runMain(service string, port int, requirements config.Requirements) error {
	cfg, err := config.Load(service, port, requirements)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return Run(ctx, cfg, requirements)
}

func Run(ctx context.Context, cfg config.Config, required config.Requirements) error {
	logger := logging.New(cfg.App.Service, cfg.App.Env, cfg.App.LogLevel)
	startCtx, cancel := context.WithTimeout(ctx, cfg.HTTP.ReadTimeout)
	defer cancel()

	t, err := telemetry.Init(startCtx, cfg)
	if err != nil {
		return errors.New("cannot initialize telemetry")
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		if err := t.Shutdown(ctx); err != nil {
			logger.Warn("telemetry shutdown incomplete")
		}
	}()

	var dependencies []connection
	defer func() {
		for i := len(dependencies) - 1; i >= 0; i-- {
			if err := dependencies[i].Close(); err != nil {
				logger.Warn("dependency shutdown incomplete", "dependency", dependencies[i].Name())
			}
		}
	}()

	if required.Database {
		pool, err := database.Open(startCtx, cfg.Database.URL)
		if err != nil {
			return errors.New("cannot initialize PostgreSQL from DATABASE_URL")
		}
		dependencies = append(dependencies, pool)
		t.TrackPool(pool.Pool())
	}
	if required.Redis {
		client, err := cache.Connect(startCtx, cfg.Redis.URL)
		if err != nil {
			return errors.New("cannot initialize Redis from REDIS_URL")
		}
		dependencies = append(dependencies, client)
	}
	if required.NATS {
		client, err := messaging.Connect(startCtx, cfg.NATS.URL)
		if err != nil {
			return errors.New("cannot initialize JetStream from NATS_URL")
		}
		dependencies = append(dependencies, client)
	}
	cancel()

	checks := make([]health.HealthChecker, 0, len(dependencies))
	for _, dependency := range dependencies {
		checks = append(checks, t.TrackDependency(dependency))
	}
	registry := health.NewRegistry(cfg.App.Service, cfg.HTTP.HealthTimeout, checks...)
	server := httpserver.New(cfg, logger, registry, t)
	servers := []*http.Server{server}
	if cfg.Telemetry.MetricsPort != 0 {
		router := http.NewServeMux()
		router.Handle("GET /metrics", t.Handler())
		servers = append(servers, &http.Server{
			Addr:              net.JoinHostPort("", strconv.Itoa(cfg.Telemetry.MetricsPort)),
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       30 * time.Second,
		})
	}

	return serve(ctx, logger, cfg.HTTP.ShutdownTimeout, servers)
}

func serve(ctx context.Context, logger *slog.Logger, timeout time.Duration, servers []*http.Server) error {
	if ctx.Err() != nil {
		return nil
	}
	listeners := make([]net.Listener, 0, len(servers))
	defer func() {
		for _, listener := range listeners {
			_ = listener.Close()
		}
	}()
	for _, server := range servers {
		listener, err := net.Listen("tcp", server.Addr)
		if err != nil {
			return fmt.Errorf("cannot listen at %s: %w", server.Addr, err)
		}
		listeners = append(listeners, listener)
	}

	results := make(chan error, len(servers))
	for i, server := range servers {
		listener := listeners[i]
		go func() {
			results <- server.Serve(listener)
		}()
		logger.Info("listener started", "address", listener.Addr().String())
	}

	var result error
	select {
	case <-ctx.Done():
	case err := <-results:
		if !errors.Is(err, http.ErrServerClosed) {
			result = err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	for _, server := range servers {
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Warn("HTTP drain deadline exceeded", "address", server.Addr)
			_ = server.Close()
			result = errors.Join(result, err)
		}
	}
	return result
}
