package tracing

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

const DefaultTracerName = "go.opentelemetry.io/otel/sdk/tracer"

// StartSpan wrap func global.TraceProvider().Tracer() of library 'otel/api/trace',
// it will be help easy and clean to use when caller call tracing with global tracer was existed
func StartSpan(ctx context.Context, spanName string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return otel.GetTracerProvider().Tracer(DefaultTracerName, trace.WithInstrumentationVersion("0.43.0")).Start(ctx, spanName, opts...)
}
