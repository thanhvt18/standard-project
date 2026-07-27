package gconsumer

import (
	"fmt"
	"log/slog"
	"runtime"

	"comx.com/golang-base-project/internal/shared/adapter/alert"
	"github.com/IBM/sarama"
)

// GConsumerGroupHandler represents a Sarama consumer group consumer
type GConsumerGroupHandler struct {
	consumerGroupName string
	ready             chan bool
	topicHandlers     map[string]TopicHandler
}

// Setup is run at the beginning of a new session, before ConsumeClaim
func (consumer GConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	// Mark the consumer as ready
	close(consumer.ready)
	return nil
}

// Cleanup is run at the end of a session, once all ConsumeClaim goroutines have exited
func (consumer GConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages().
// Once the Messages() channel is closed, the Handler must finish its processing
// loop and exit.
func (consumer GConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// NOTE:
	// Do not move the code below to a goroutine.
	// The `ConsumeClaim` itself is called within a goroutine, see:
	// https://github.com/IBM/sarama/blob/main/consumer_group.go#L27-L29
	for {
		select {
		case message, ok := <-claim.Messages():
			if !ok {
				slog.Info("message channel was closed")
				return nil
			}

			topicHandler, exists := consumer.topicHandlers[claim.Topic()]
			if !exists {
				slog.Error("not found topic handler", "topic", claim.Topic())
				session.MarkMessage(message, "")
			}

			slog.Info("process message", "topic", message.Topic, "offset", message.Offset)

			func() {
				defer func() {
					if r := recover(); r != nil {
						slog.Error("Recovered from panic:", "topic", message.Topic, "offset", message.Offset, "error", r)
						alert.GetClient().SendAlert(session.Context(), alert.FromTitleAndMessage(
							fmt.Sprintf("Error Consumer process msg topic %s offset %d", message.Topic, message.Offset),
							fmt.Sprintf("Recovered from panic: %v", r)))

						buf := make([]byte, 2048)
						buf = buf[:runtime.Stack(buf, false)]
						slog.Error("Stack trace:", "trace", buf)

						_, file, line, ok := runtime.Caller(3)
						if ok {
							slog.Error("Panic occurred", "in file", file, "at line", line)
						}
					}
				}()

				err := topicHandler.Process(session.Context(), message)
				if err != nil {
					slog.Error("failed message process", "topic", message.Topic, "offset", message.Offset, "error", err)
				} else {
					session.MarkMessage(message, "")
				}
			}()

		// Should return when `session.Context()` is done.
		// If not, will raise `ErrRebalanceInProgress` or `read tcp <ip>:<port>: i/o timeout` when kafka rebalance. see:
		// https://github.com/IBM/sarama/issues/1192
		case <-session.Context().Done():
			return nil
		}
	}
}
