// Package telemetry configures OpenTelemetry with OTLP gRPC exporter for
// distributed tracing. Setup is optional: if the endpoint is empty, a no-op
// shutdown function is returned, making observability opt-in.
package telemetry
