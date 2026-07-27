package ainternal

import (
	v1 "comx.com/golang-base-project/internal/api/controller/rest/ainternal/v1"
	"github.com/gin-gonic/gin"
)

func UseRouters(r *gin.Engine) {
	v1.InitAccountController().UseRoutes(r)
}
