package customer_onboard

import (
	"context"
	"gimo.com/golang-base-project/configs"
	"gimo.com/golang-base-project/internal/shared/utils/zaplog_util"
	"gimo.com/golang-base-project/library/gkafka/gproducer"
	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

type Consumer struct {
}

func (Consumer) Process(ctx context.Context, message *sarama.ConsumerMessage) error {
	logger := zaplog_util.Extract(ctx)
	logger.Info("customerOnboardChangedTopic", zap.String("message", string(message.Value)))

	producer := gproducer.GetProducer()
	if err := producer.SendMsg(ctx, configs.GetConfig().KafkaTopic.Hello, "1", "new user X"); err != nil {
		logger.Error("error send kafka", zap.Error(err))
	}

	return nil
}
