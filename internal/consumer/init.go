package consumer

import (
	"gimo.com/golang-base-project/configs"
	"gimo.com/golang-base-project/internal/consumer/consumer_wrapper/logger_consumer_wrapper"
	"gimo.com/golang-base-project/internal/consumer/customer_onboard"
	"gimo.com/golang-base-project/internal/consumer/customer_onboard_status"
	"gimo.com/golang-base-project/internal/consumer/helloworld"
	"gimo.com/golang-base-project/library/gkafka/gconsumer"
	"gimo.com/golang-base-project/library/gserver"
	"go.uber.org/zap"
)

func InitSever(cfg configs.Config, logger *zap.Logger) {
	go func() {
		server := gserver.NewGinServer(cfg.Server.Name, cfg.Server.Version)
		server.Run(cfg.Server.Port)
	}()

	baseConsumer := logger_consumer_wrapper.Init(logger)

	consumerGroup := gconsumer.NewConsumerGroup(cfg.Kafka, map[string]gconsumer.TopicHandler{
		helloWorldTopic:                   baseConsumer.Wrap(helloworld.Consumer{}),
		customerOnboardStatusChangedTopic: baseConsumer.Wrap(customer_onboard_status.Consumer{}),
		customerOnboardChangedTopic:       baseConsumer.Wrap(customer_onboard.Consumer{}),
	})
	consumerGroup.StartConsumeMessage(cfg)
}
