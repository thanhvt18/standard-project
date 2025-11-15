package cmd

import (
	"context"
	"gimo.com/golang-base-project/configs"
	"gimo.com/golang-base-project/internal/api"
	"gimo.com/golang-base-project/internal/consumer"
	"gimo.com/golang-base-project/internal/job"
	"gimo.com/golang-base-project/internal/shared/adapter/alert"
	"gimo.com/golang-base-project/library/gdatabase"
	"gimo.com/golang-base-project/library/gdatabase/migrate"
	"gimo.com/golang-base-project/library/gkafka/gproducer"
	"gimo.com/golang-base-project/library/monitor"
	"gimo.com/golang-base-project/library/tracing"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/sagikazarmark/slog-shim"
	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
	"os"
)

func Run(args []string) error {
	cfg, err := configs.Load()
	if err != nil {
		return err
	}

	// init log
	logger, err := cfg.Log.Build()
	if err != nil {
		return err
	}

	// setup alert client
	alert.InitAlertClient()

	// Set up OpenTelemetry.
	otelShutdown, err := tracing.SetupOTelSDK(context.Background(), cfg.Trace, cfg.Server.Name)
	if err != nil {
		slog.Error(err.Error())
	}
	defer otelShutdown(context.Background())

	// Setup Prometheus
	prometheus.MustRegister(monitor.HttpRequests)

	app := cli.NewApp()
	app.Name = "service"

	app.Commands = []*cli.Command{
		{
			Name:  "server",
			Usage: "start grpc/http server",
			Action: func(ctx *cli.Context) error {
				return serverAction(ctx, cfg, logger)
			},
		},
		{
			Name:  "consumer",
			Usage: "start consumer",
			Action: func(ctx *cli.Context) error {
				return consumerAction(ctx, cfg, logger)
			},
		},
		{
			Name:  "job",
			Usage: "start job",
			Action: func(ctx *cli.Context) error {
				return jobAction(ctx, cfg, logger)
			},
		},
		{
			Name:        "migrate",
			Usage:       "doing database migration",
			Subcommands: migrate.CliCommand(cfg.MigrationFolder, cfg.MySQL),
		},
	}

	if err = app.Run(os.Args); err != nil {
		return err
	}
	return nil
}

func serverAction(ctx *cli.Context, cfg configs.Config, logger *zap.Logger) error {
	_, err := gdatabase.InitDB(cfg.MySQL)
	if err != nil {
		return err
	}

	gproducer.SetupProducer(cfg.Kafka)
	defer gproducer.CloseProducer()

	api.InitHttpSever(cfg, logger)
	return nil
}

func consumerAction(ctx *cli.Context, cfg configs.Config, logger *zap.Logger) error {
	gproducer.SetupProducer(cfg.Kafka)
	defer gproducer.CloseProducer()

	consumer.InitSever(cfg, logger)
	return nil
}

func jobAction(ctx *cli.Context, cfg configs.Config, logger *zap.Logger) error {
	job.Handle(cfg, logger)
	return nil
}
