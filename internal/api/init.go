package api

import (
	docs "gimo.com/golang-base-project/api/docs"
	"gimo.com/golang-base-project/configs"
	"gimo.com/golang-base-project/internal/api/controller/rest/admin"
	"gimo.com/golang-base-project/internal/api/controller/rest/ainternal"
	"gimo.com/golang-base-project/internal/api/controller/rest/app"
	"gimo.com/golang-base-project/internal/api/middleware/authorizer"
	"gimo.com/golang-base-project/internal/api/middleware/ctxzap"
	"gimo.com/golang-base-project/internal/api/middleware/log"
	"gimo.com/golang-base-project/internal/api/middleware/recovery"
	"gimo.com/golang-base-project/internal/api/middleware/trace"
	"gimo.com/golang-base-project/library/gserver"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"net/http"
)

// Register Client type
func registerController(r *gin.Engine) {
	ainternal.UseRouters(r)
	admin.UseRouters(r)
	app.UseRouters(r)
}

// Register middleware
func registerMiddleware(r *gin.Engine, cfg configs.Config, logger *zap.Logger) {
	r.Use(
		gin.CustomRecovery(recovery.CustomRecoveryMiddleware),
		trace.OtelMiddleware(),
		ctxzap.ZapLoggerMiddleware(logger),
		log.HttpRequestLoggerMiddleware(),
		authorizer.DoFilterInternalMiddleware(cfg),
		authorizer.DoFilterIAMMiddleware(),
	)
}

// @BasePath /api/v1
// PingExample godoc
// @Summary ping example
// @Schemes
// @Description do ping
// @Tags example
// @Accept json
// @Produce json
// @Success 200 {string} Helloworld
// @Router /helloworld [get]
func Helloworld(g *gin.Context) {
	g.JSON(http.StatusOK, "helloworld")
}

func InitHttpSever(cfg configs.Config, logger *zap.Logger) {
	server := gserver.NewGinServer(cfg.Server.Name, cfg.Server.Version)
	server.GET("/hello-world", Helloworld)

	// middleware
	registerMiddleware(server.Engine, cfg, logger)

	registerController(server.Engine)

	server.Engine.Static("/assets", "./assets")

	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/api/v1"
	server.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	server.Run(cfg.Server.Port)
}
