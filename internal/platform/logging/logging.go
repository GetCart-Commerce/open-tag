// Package logging initializes the shared JSON logger.
package logging

import (
	"log/slog"
	"os"
)

func New(service, environment, level string) *slog.Logger {
	var threshold slog.Level
	_ = threshold.UnmarshalText([]byte(level))
	handler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: threshold})
	return slog.New(handler).With("service", service, "environment", environment)
}
