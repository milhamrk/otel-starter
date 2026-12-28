// Package tracing wires the standard OTLP/gRPC exporter into the Go SDK.
package tracing

import (
	"context"
	"os"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
)

// InitTracer defaults to local development. Remote endpoints use the exporter's
// standard OTEL_* environment settings, including TLS and per-signal overrides.
func InitTracer(ctx context.Context) (*trace.TracerProvider, error) {
	var opts []otlptracegrpc.Option
	if os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") == "" && os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		opts = append(opts, otlptracegrpc.WithEndpointURL("http://127.0.0.1:4317"))
	}
	exporter, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, err
	}
	name := os.Getenv("OTEL_SERVICE_NAME")
	if name == "" {
		name = "otel-starter"
	}
	return trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.NewSchemaless(attribute.String("service.name", name))),
	), nil
}
