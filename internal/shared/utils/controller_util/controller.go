package controller_util

import (
	"errors"
	"gimo.com/golang-base-project/internal/shared/gerror"
	"gimo.com/golang-base-project/internal/shared/utils/response"
	"github.com/gin-gonic/gin"
)

func Friendly(businessFunc func(ctx *gin.Context) (any, gerror.GError)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		result, err := businessFunc(ctx)
		if !errors.Is(err, gerror.Nil) {
			response.WriteGimoError(ctx, err)
			return
		}
		response.WriteGimoResponse(ctx, result)
	}
}
