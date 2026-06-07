// Package logging provides a structured slog logger configured for the app.
// Logs intentionally avoid PII and never include VPN traffic data.
package logging

import (
	"log/slog"
	"os"
)

// New returns a JSON logger in production and a text logger otherwise.
func New(env string) *slog.Logger {
	level := slog.LevelInfo
	if env != "production" {
		level = slog.LevelDebug
	}
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: level}
	if env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	return slog.New(handler)
}
