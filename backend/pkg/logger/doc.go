// Package logger provides slog-based structured logging with environment-aware
// handler selection. In development mode it uses tint for colorized,
// human-readable output with source locations. In production mode it uses
// the standard JSON handler for log aggregators. Supports the NO_COLOR
// environment variable (no-color.org).
package logger
