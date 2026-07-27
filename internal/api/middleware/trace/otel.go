package trace

import (
	"strings"

	"comx.com/golang-base-project/library/tracing"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
)

func OtelMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.Contains(c.Request.URL.Path, "/actuator") ||
			strings.Contains(c.Request.URL.Path, "/swagger") ||
			strings.Contains(c.Request.URL.Path, "/assets") {
			c.Next()
		} else {
			ctx, span := tracing.StartSpan(c.Request.Context(), "gin-server")
			defer span.End()

			c.Request = c.Request.WithContext(ctx)

			c.Next()

			span.SetAttributes(
				attribute.String("http.method", c.Request.Method),
				attribute.String("http.path", c.Request.URL.Path),
				attribute.Int("http.status_code", c.Writer.Status()),
			)
		}
	}
}

func GetTraceID(ctx *gin.Context) string {
	var traceID, _ = tracing.GetSpan(ctx.Request.Context())
	return traceID
}

func GetSpanID(ctx *gin.Context) string {
	var _, spanID = tracing.GetSpan(ctx.Request.Context())
	return spanID
}
