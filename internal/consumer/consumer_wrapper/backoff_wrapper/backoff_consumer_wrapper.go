package backoff_wrapper

import (
	"context"
	"time"

	"comx.com/golang-base-project/library/gkafka/gconsumer"
	"github.com/IBM/sarama"
	"github.com/cenkalti/backoff/v4"
	"go.uber.org/zap"
)

type (
	BackoffConsumerWrapper struct {
		consumer            gconsumer.TopicHandler
		InitialInterval     time.Duration
		RandomizationFactor float64
		Multiplier          float64
		MaxInterval         time.Duration
		MaxElapsedTime      time.Duration
	}
)

func Init(logger *zap.Logger) BackoffConsumerWrapper {
	return BackoffConsumerWrapper{
		nil,
		50 * time.Millisecond,
		0.5,
		1.5,
		2 * time.Second,
		5 * time.Second,
	}
}

// TODO: option pattern
func (c BackoffConsumerWrapper) Wrap(consumer gconsumer.TopicHandler) gconsumer.TopicHandler {
	return BackoffConsumerWrapper{
		consumer,
		c.InitialInterval,
		c.RandomizationFactor,
		c.Multiplier,
		c.MaxInterval,
		c.MaxElapsedTime,
	}
}

func (c BackoffConsumerWrapper) Process(ctx context.Context, message *sarama.ConsumerMessage) error {

	boff := backoff.NewExponentialBackOff()
	boff.InitialInterval = c.InitialInterval
	boff.RandomizationFactor = c.RandomizationFactor
	boff.Multiplier = c.Multiplier
	boff.MaxInterval = c.MaxInterval
	boff.MaxElapsedTime = c.MaxElapsedTime
	boff.MaxElapsedTime = c.MaxElapsedTime

	err := backoff.Retry(func() error {
		return c.consumer.Process(ctx, message)
	}, boff)
	return err
}
