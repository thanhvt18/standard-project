package job

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"comx.com/golang-base-project/configs"
	"comx.com/golang-base-project/internal/job/helloworld"
	"go.uber.org/zap"
)

func doWork(ctx context.Context, cfg configs.Config) {
	switch cfg.JobName {
	case helloWorldJob:
		helloworld.HelloWordJob{}.Handle()
	default:
		panic("not found handler for job " + cfg.JobName)
	}
}

func Handle(cfg configs.Config, logger *zap.Logger) {

	ctx, cancel := context.WithCancel(context.Background())
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		logger.Info("Signal received, cancelling context...")
		cancel()
	}()

	func() {
		for {
			select {
			case <-ctx.Done():
				logger.Info("Context cancelled, stopping work")
				return
			default:
				doWork(ctx, cfg)
				return
			}
		}
	}()
}
