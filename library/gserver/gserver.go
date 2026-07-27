package gserver

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"comx.com/golang-base-project/library/gvalidator"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type (
	Server struct {
		*gin.Engine
	}
)

func NewGinServer(name, version string) *Server {
	slog.Info("--- Create Gin Server ---")
	router := gin.New()
	binding.Validator = gvalidator.GetInstance()
	registerHealthRouter(router, name, version)

	return &Server{router}
}

func (s Server) Run(port int64) {
	slog.Info("--- Start Gin Server ---", "port", port)
	srv := &http.Server{
		Addr:    ":" + strconv.FormatInt(port, 10),
		Handler: s.Engine,
	}

	go func() {
		// service connections
		slog.Info("Gin Server up and running!...")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("listen: " + err.Error() + "\n")
		}
	}()

	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server Shutdown:", err)
	}

	select {
	case <-ctx.Done():
		slog.Info("timeout of 5 seconds.")
	}
	slog.Info("Server exiting")
}

func registerHealthRouter(router *gin.Engine, name, version string) {
	router.GET("/actuator/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "UP"})
	})
	router.GET("/actuator/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"version": version, "description": name})
	})
	router.GET("/actuator/prometheus", prometheusHandler())
}

func prometheusHandler() gin.HandlerFunc {
	h := promhttp.Handler()
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
