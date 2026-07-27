package authorizer

import (
	"encoding/base64"
	"strings"

	"comx.com/golang-base-project/configs"
	"comx.com/golang-base-project/internal/api/middleware/ctxzap"
	"comx.com/golang-base-project/internal/shared/gerror"
	"comx.com/golang-base-project/internal/shared/utils/response"
	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func DoFilterInternalMiddleware(cfg configs.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isInternalPath(c.Request.URL.String()) {
			c.Next()
		} else {
			authHeader := c.GetHeader("Authorization")
			if strings.TrimSpace(authHeader) == "" {
				zaplog_util.Extract(c).Debug("Authorization header required")
				response.WriteComxError(c, gerror.ErrAccessDenied)
				return
			}

			prefix := "Basic "
			if !strings.HasPrefix(authHeader, prefix) {
				zaplog_util.Extract(c).Debug("Invalid authentication method")
				response.WriteComxError(c, gerror.ErrAccessDenied)
				return
			}

			encodedCredentials := strings.TrimPrefix(authHeader, prefix)
			decodedBytes, err := base64.StdEncoding.DecodeString(encodedCredentials)
			if err != nil {
				zaplog_util.Extract(c).Debug("Invalid authorization header")
				response.WriteComxError(c, gerror.ErrAccessDenied)
				return
			}

			credentials := strings.SplitN(string(decodedBytes), ":", 2)
			var usename = credentials[0]
			var password = credentials[1]

			services := cfg.InternalService.Authentication.ToMap()
			isMatch := false
			serviceMatch := ""
			for service, secret := range services {
				if service == usename && secret == password {
					isMatch = true
					serviceMatch = service
					break
				}
			}

			if isMatch {
				ctxzap.AddField(c, zap.Any("internal_service", serviceMatch))
				c.Next()
			} else {
				zaplog_util.Extract(c).Debug("No internal service match username and password")
				response.WriteComxError(c, gerror.ErrAccessDenied)
			}
		}
	}
}
