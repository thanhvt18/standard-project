package zaplog_util

import (
	"context"

	"comx.com/golang-base-project/internal/shared/constant"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Extract(ctx context.Context) *zap.Logger {
	if ginCtx, ok := ctx.(*gin.Context); ok {
		if ginLogger := ginCtx.Request.Context().Value(constant.ZapFieldContext); ginLogger != nil {
			return ginLogger.(*zap.Logger)
		}
	}

	if ctxLogger := ctx.Value(constant.ZapFieldContext); ctxLogger != nil {
		return ctxLogger.(*zap.Logger)
	}
	return zap.L()
}
