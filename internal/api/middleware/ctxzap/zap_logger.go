package ctxzap

import (
	"context"

	"comx.com/golang-base-project/internal/api/middleware/trace"
	"comx.com/golang-base-project/internal/shared/constant"
	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"comx.com/golang-base-project/library/custom/zap_log"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ZapLoggerMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var traceIdLogger = logger.With(zap.Any(zap_log.TraceIdZapField, trace.GetTraceID(c)), zap.Any(zap_log.SpanIdZapField, trace.GetSpanID(c)))

		requestCtx := c.Request.Context()
		c.Request = c.Request.WithContext(context.WithValue(requestCtx, constant.ZapFieldContext, traceIdLogger))

		c.Next()
	}
}

func Info(ctx *gin.Context, msg string, fields ...zap.Field) {
	zaplog_util.Extract(ctx).Info(msg+" traceID="+trace.GetTraceID(ctx), fields...)
}

func Debug(ctx *gin.Context, msg string, fields ...zap.Field) {
	zaplog_util.Extract(ctx).Debug(msg+" traceID="+trace.GetTraceID(ctx), fields...)
}

func Warn(ctx *gin.Context, msg string, fields ...zap.Field) {
	zaplog_util.Extract(ctx).Warn(msg+" traceID="+trace.GetTraceID(ctx), fields...)
}

func Error(ctx *gin.Context, msg string, fields ...zap.Field) {
	zaplog_util.Extract(ctx).Error(msg+" traceID="+trace.GetTraceID(ctx), fields...)
}

func Panic(ctx *gin.Context, msg string, fields ...zap.Field) {
	zaplog_util.Extract(ctx).Panic(msg+" traceID="+trace.GetTraceID(ctx), fields...)
}

func AddField(c *gin.Context, field zap.Field) {
	logger := zaplog_util.Extract(c)
	logger = logger.With(field)

	c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), constant.ZapFieldContext, logger))
}
