package logger

import (
	"log/slog"
	"os"
	"strings"
)

var defaultLogger = slog.Default()

// Init configures the global structured logger based on the environment
// ("production" uses JSON output at Info level; other values use text output at Debug level).
func Init(env string) *slog.Logger {
	var handler slog.Handler

	if strings.EqualFold(strings.TrimSpace(env), "production") {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		})
	}

	l := slog.New(handler)
	defaultLogger = l
	slog.SetDefault(l)
	return l
}

// Default returns the configured logger instance.
func Default() *slog.Logger {
	return defaultLogger
}

// Debug logs a message at Debug level.
func Debug(msg string, args ...any) {
	defaultLogger.Debug(msg, args...)
}

// Info logs a message at Info level.
func Info(msg string, args ...any) {
	defaultLogger.Info(msg, args...)
}

// Warn logs a message at Warn level.
func Warn(msg string, args ...any) {
	defaultLogger.Warn(msg, args...)
}

// Error logs a message at Error level.
func Error(msg string, args ...any) {
	defaultLogger.Error(msg, args...)
}
