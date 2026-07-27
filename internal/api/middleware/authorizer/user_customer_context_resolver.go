package authorizer

import (
	"comx.com/golang-base-project/internal/shared/constant"
	"comx.com/golang-base-project/internal/shared/gerror"
	"comx.com/golang-base-project/internal/shared/utils/jsoniter"
	"comx.com/golang-base-project/internal/shared/utils/response"
	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func DoFilterIAMMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		url := c.Request.URL.String()
		if isInternalPath(url) || isActuatorPath(url) ||
			isCommonPath(url) || isFilePath(url) {
			c.Next()
		} else {
			var userInfoStr = c.GetHeader(constant.X_USER_INFO)

			globalUser := GlobalUserInfo{}
			err := jsoniter.Unmarshal([]byte(userInfoStr), &globalUser)
			if err != nil {
				zaplog_util.Extract(c).Error("error parse globalUser failed", zap.Error(err))
				response.WriteComxError(c, gerror.ErrAccessDenied)
				return
			}

			if globalUser.Type == "USER" {
				c.Set("user", globalUser.User)
			} else if globalUser.Type == "CUSTOMER" {
				c.Set("customer", globalUser.Customer)
			}
			c.Next()
		}
	}
}
