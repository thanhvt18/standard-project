package log

import (
	"strings"
	"time"

	"comx.com/golang-base-project/internal/api/middleware/ctxzap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func HttpRequestLoggerMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if strings.Contains(ctx.Request.URL.Path, "/actuator") ||
			strings.Contains(ctx.Request.URL.Path, "/swagger") ||
			strings.Contains(ctx.Request.URL.Path, "/assets") {
			ctx.Next()
		} else {
			// Log the start time
			startTime := time.Now()

			// Process request
			ctx.Next()

			// Calculate the duration
			duration := time.Since(startTime)

			// Log the request path and the duration
			ctxzap.Info(ctx, "http log request",
				zap.Any("path", ctx.Request.URL.Path),
				zap.Any("status", ctx.Writer.Status()),
				zap.Any("duration", duration),
			)
		}
	}
}
