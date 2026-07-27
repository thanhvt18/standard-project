package response

import (
	"context"
	"net/http"

	"comx.com/golang-base-project/internal/shared/adapter/alert"
	"comx.com/golang-base-project/internal/shared/constant"
	"comx.com/golang-base-project/internal/shared/gerror"
	"comx.com/golang-base-project/library/tracing"
	"github.com/gin-gonic/gin"
)

type ComxCommonResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Result  any    `json:"result"`
	TraceId string `json:"trace_id"`
}

func WriteComxResponse(c *gin.Context, result any) {
	c.JSON(200, ComxCommonResponse{
		Code:    constant.SUCCESS_CODE,
		Message: constant.SUCCESS_MESSAGE,
		Result:  result,
		TraceId: getTraceId(c),
	})
}

func WriteComxError(c *gin.Context, err gerror.GError) {
	if err.ShouldAlert {
		sendAlert(c, alert.FromComxException(err))
	}
	c.AbortWithStatusJSON(err.HttpStatus, ComxCommonResponse{
		Code:    err.Code,
		Message: err.Message,
		Result:  nil,
		TraceId: getTraceId(c),
	})
}

func WriteInternalError(c *gin.Context, err error) {
	sendAlert(c, alert.FromInternalException(err))
	c.AbortWithStatusJSON(http.StatusInternalServerError, ComxCommonResponse{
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
