package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
)

func New(level, env string, w io.Writer) *slog.Logger {
	lvl := parseLevel(level)

	if env != "production" {
		return slog.New(tint.NewHandler(w, &tint.Options{
			Level:      lvl,
			AddSource:  true,
			NoColor:    os.Getenv("NO_COLOR") != "",
			TimeFormat: time.Kitchen,
		}))
	}

	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: lvl,
	}))
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func PrintBanner(w io.Writer, appName, env string, port int) {
	_, _ = fmt.Fprintf(w, "\n  ʕ ◕ᴥ◕ ʔ  %s | env: %s | port: %d\n\n", appName, env, port)
}
