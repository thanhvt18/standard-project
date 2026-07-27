package helloworld

import (
	"context"
	"fmt"

	"comx.com/golang-base-project/configs"
	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"comx.com/golang-base-project/library/gkafka/gproducer"
	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

type Consumer struct {
}

func (Consumer) Process(ctx context.Context, message *sarama.ConsumerMessage) error {
	logger := zaplog_util.Extract(ctx)
	logger.Info("hello world", zap.String("message", string(message.Value)))

	cfg := configs.GetConfig()
	err := gproducer.GetProducer().SendMsg(ctx, cfg.KafkaTopic.Hi, "1", fmt.Sprintf("hi %v", string(message.Value)))
	if err != nil {
		logger.Error(err.Error())
	}
	return nil
}
