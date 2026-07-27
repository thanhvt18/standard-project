package controller_util

import (
	"errors"

	"comx.com/golang-base-project/internal/shared/gerror"
	"comx.com/golang-base-project/internal/shared/utils/response"
	"github.com/gin-gonic/gin"
)

func Friendly(businessFunc func(ctx *gin.Context) (any, gerror.GError)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		result, err := businessFunc(ctx)
		if !errors.Is(err, gerror.Nil) {
			response.WriteComxError(ctx, err)
			return
		}
		response.WriteComxResponse(ctx, result)
	}
}
