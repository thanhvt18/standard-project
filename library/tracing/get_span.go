package tracing

import (
	"context"
	"go.opentelemetry.io/otel/trace"
)

func GetSpan(ctx context.Context) (string, string) {
	span := trace.SpanFromContext(ctx)

	sc := span.SpanContext()

	traceID := sc.TraceID()
	spanID := sc.SpanID()

	return traceID.String(), spanID.String()
}
