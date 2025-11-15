package response

import (
	"context"
	"gimo.com/golang-base-project/internal/shared/adapter/alert"
	"gimo.com/golang-base-project/internal/shared/constant"
	"gimo.com/golang-base-project/internal/shared/gerror"
	"gimo.com/golang-base-project/library/tracing"
	"github.com/gin-gonic/gin"
	"net/http"
)

type GimoCommonResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Result  any    `json:"result"`
	TraceId string `json:"trace_id"`
}

func WriteGimoResponse(c *gin.Context, result any) {
	c.JSON(200, GimoCommonResponse{
		Code:    constant.SUCCESS_CODE,
		Message: constant.SUCCESS_MESSAGE,
		Result:  result,
		TraceId: getTraceId(c),
	})
}

func WriteGimoError(c *gin.Context, err gerror.GError) {
	if err.ShouldAlert {
		sendAlert(c, alert.FromGimoException(err))
	}
	c.AbortWithStatusJSON(err.HttpStatus, GimoCommonResponse{
		Code:    err.Code,
		Message: err.Message,
		Result:  nil,
		TraceId: getTraceId(c),
	})
}

func WriteInternalError(c *gin.Context, err error) {
	sendAlert(c, alert.FromInternalException(err))
	c.AbortWithStatusJSON(http.StatusInternalServerError, GimoCommonResponse{
		Code:    constant.INTERNAL_SERVER_ERROR_CODE,
		Message: constant.INTERNAL_SERVER_ERROR_MESSAGE,
		Result:  nil,
		TraceId: getTraceId(c),
	})
}

func sendAlert(ctx context.Context, message *alert.Alert) {
	alertClient := alert.GetClient()
	alertClient.SendAlert(ctx, message)
}

func getTraceId(ctx *gin.Context) string {
	var traceID, _ = tracing.GetSpan(ctx.Request.Context())
	return traceID
}
