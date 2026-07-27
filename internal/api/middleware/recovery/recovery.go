package recovery

import (
	"errors"
	"fmt"

	"comx.com/golang-base-project/internal/shared/utils/response"
	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"github.com/gin-gonic/gin"
)

func CustomRecoveryMiddleware(c *gin.Context, recovered interface{}) {
	if err, ok := recovered.(string); ok {
		zaplog_util.Extract(c).Error(err)
		response.WriteInternalError(c, fmt.Errorf(err))
		return
	}
	response.WriteInternalError(c, errors.New("internal server error"))
}
