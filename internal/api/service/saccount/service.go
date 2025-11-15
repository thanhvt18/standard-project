package saccount

import (
	"gimo.com/golang-base-project/internal/shared/utils/zaplog_util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type (
	Service struct {
	}
)

func InitService() Service {
	return Service{}
}

func (s Service) GetAccountById(c *gin.Context, accountId int64) string {
	zaplog_util.Extract(c).Info("Account 111 details", zap.Any("phone", "123456"))
	return "Account 111 details"
}
