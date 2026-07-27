package logger_consumer_wrapper

import (
	"context"

	"comx.com/golang-base-project/internal/shared/constant"
	"comx.com/golang-base-project/library/custom/zap_log"
	"comx.com/golang-base-project/library/gkafka/gconsumer"
	"comx.com/golang-base-project/library/tracing"
	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

type (
	LoggerConsumerWrapper struct {
		logger   *zap.Logger
		consumer gconsumer.TopicHandler
	}
)

func Init(logger *zap.Logger) LoggerConsumerWrapper {
	return LoggerConsumerWrapper{
		logger: logger,
	}
}

func (c LoggerConsumerWrapper) Wrap(consumer gconsumer.TopicHandler) gconsumer.TopicHandler {
	return LoggerConsumerWrapper{
		c.logger,
		consumer,
	}
}

func (c LoggerConsumerWrapper) Process(ctx context.Context, message *sarama.ConsumerMessage) error {
	traceId, spanId := tracing.GetSpan(ctx)
	logger := c.logger.With(zap.Any(zap_log.TraceIdZapField, traceId), zap.Any(zap_log.SpanIdZapField, spanId))
	loggerCtx := context.WithValue(ctx, constant.ZapFieldContext, logger)
	if c.consumer == nil {
		logger.Error("error LoggerConsumerWrapper consumer is nil")
		return nil
	}

	err := c.consumer.Process(loggerCtx, message)
	if err != nil {
		logger.Error("error happen when consume message", zap.String("topic", message.Topic),
			zap.String("message", string(message.Value)))
	}
	return err
}
