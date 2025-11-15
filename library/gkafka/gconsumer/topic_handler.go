package gconsumer

import (
	"context"
	"github.com/IBM/sarama"
)

type (
	TopicHandler interface {
		Process(ctx context.Context, message *sarama.ConsumerMessage) error
	}
)
