package logger

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name  string
		level string
	}{
		{"debug level", "debug"},
		{"info level", "info"},
		{"warn level", "warn"},
		{"error level", "error"},
		{"unknown defaults to info", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			l := New(tt.level, "production", &buf)
			if l == nil {
				t.Fatal("expected logger, got nil")
			}

			l.Error("test message", "key", "value")

			output := buf.String()
			if !strings.Contains(output, "test message") {
				t.Errorf("expected log output to contain 'test message', got %q", output)
			}
		})
	}
}

func TestNew_ProdMode(t *testing.T) {
	var buf bytes.Buffer
	l := New("info", "production", &buf)

	l.Info("prod log", "key", "value")

	var m map[string]any
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("expected valid JSON in production mode, got %q: %v", buf.String(), err)
	}

	if msg, ok := m["msg"].(string); !ok || msg != "prod log" {
		t.Errorf("expected msg 'prod log', got %v", m["msg"])
	}
}

func TestNew_DevMode(t *testing.T) {
	var buf bytes.Buffer
	l := New("info", "development", &buf)

	l.Info("dev log", "key", "value")

	output := buf.String()
	var m map[string]any
	if err := json.Unmarshal([]byte(output), &m); err == nil {
		t.Error("expected non-JSON output in dev mode, but got valid JSON")
	}

	if !strings.Contains(output, "dev log") {
		t.Errorf("expected output to contain 'dev log', got %q", output)
	}
}

func TestNew_DevMode_NoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	var buf bytes.Buffer
	l := New("info", "development", &buf)

	l.Info("no color log")

	output := buf.String()
	if strings.Contains(output, "\033[") {
		t.Errorf("expected no ANSI escape codes with NO_COLOR=1, got %q", output)
	}

	if !strings.Contains(output, "no color log") {
		t.Errorf("expected output to contain 'no color log', got %q", output)
	}
}

func TestNew_DevMode_AddSource(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	var buf bytes.Buffer
	l := New("info", "development", &buf)

	l.Info("source log")

	output := buf.String()
	if !strings.Contains(output, ".go:") {
		t.Errorf("expected source file reference (.go:) in dev mode, got %q", output)
	}
}

func TestPrintBanner(t *testing.T) {
	var buf bytes.Buffer
	PrintBanner(&buf, "myapp", "development", 8080)

	output := buf.String()
	for _, want := range []string{"myapp", "development", "8080", "ʕ ◕ᴥ◕ ʔ"} {
		if !strings.Contains(output, want) {
			t.Errorf("expected banner to contain %q, got %q", want, output)
		}
	}
}
