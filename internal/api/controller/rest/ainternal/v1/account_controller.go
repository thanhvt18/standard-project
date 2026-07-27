package v1

import (
	"comx.com/golang-base-project/internal/api/controller/rest/ainternal/v1/dto"
	"comx.com/golang-base-project/internal/api/service/saccount"
	"comx.com/golang-base-project/internal/shared/gerror"
	"comx.com/golang-base-project/internal/shared/utils/response"
	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type (
	AccountController struct {
		accountService AccountService
	}

	AccountService interface {
		GetAccountById(c *gin.Context, accountId int64) string
	}
)

func InitAccountController() AccountController {
	return AccountController{
		accountService: saccount.InitService(),
	}
}

func (a AccountController) UseRoutes(r *gin.Engine) {
	users := r.Group("/api/v1/internal/accounts")
	{
		users.GET("/:id", a.GetAccount)
		users.POST("", a.CreateNewAccount)
	}
}

func (a AccountController) GetAccount(c *gin.Context) {
	account := a.accountService.GetAccountById(c, 111)
	r := gin.H{"message": account}
	response.WriteComxResponse(c, r)
}

func (a AccountController) CreateNewAccount(c *gin.Context) {
	var request dto.CreateNewAccountRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.WriteComxError(c, gerror.ErrBadRequest.WithParam(err.Error()))
		return
	}

	log := zaplog_util.Extract(c)
	log.Info("request", zap.Any("body", request))
}
