package customer_onboard_status

import (
	"context"

	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

type Consumer struct {
}

func (Consumer) Process(ctx context.Context, message *sarama.ConsumerMessage) error {
	logger := zaplog_util.Extract(ctx)
	logger.Info("customerOnboardStatusChangedTopic", zap.String("message", string(message.Value)))
	return nil
}
