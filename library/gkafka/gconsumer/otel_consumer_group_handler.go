package gconsumer

import (
	"fmt"
	"log/slog"
	"runtime"
	"strconv"

	"comx.com/golang-base-project/internal/shared/adapter/alert"
	"comx.com/golang-base-project/library/tracing"
	"github.com/IBM/sarama"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

type (
	GOtelConsumerGroupHandler struct {
		GConsumerGroupHandler
		config OtelConfig
	}

	OtelConfig struct {
		TracerProvider trace.TracerProvider
		Propagators    propagation.TextMapPropagator
	}

	ConsumerMessageCarrier struct {
		msg *sarama.ConsumerMessage
	}
)

func newGOtelConsumerGroupHandler(handler GConsumerGroupHandler) *GOtelConsumerGroupHandler {
	return &GOtelConsumerGroupHandler{
		handler,
		newOtelConfig(),
	}
}

func newOtelConfig() OtelConfig {
	cfg := OtelConfig{
		Propagators:    otel.GetTextMapPropagator(),
		TracerProvider: otel.GetTracerProvider(),
	}
	return cfg
}

func (consumer GOtelConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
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

			// create tracing context
			carrier := newConsumerMessageCarrier(message)
			parentSpanContext := consumer.config.Propagators.Extract(session.Context(), carrier)
			// Create a span.
			opts := []trace.SpanStartOption{
				trace.WithAttributes([]attribute.KeyValue{
					semconv.MessagingKafkaConsumerGroup(consumer.consumerGroupName),
					semconv.MessagingSystem("kafka"),
					semconv.MessagingDestinationKindTopic,
					semconv.MessagingDestinationName(message.Topic),
					semconv.MessagingOperationReceive,
					semconv.MessagingMessageID(strconv.FormatInt(message.Offset, 10)),
					semconv.MessagingKafkaSourcePartition(int(message.Partition)),
				}...),
				trace.WithSpanKind(trace.SpanKindConsumer),
			}
			newCtx, span := tracing.StartSpan(parentSpanContext, fmt.Sprintf("%s receive", message.Topic), opts...)

			slog.Info("process message", "topic", message.Topic, "offset", message.Offset)

			func() {
				defer func() {
					if r := recover(); r != nil {
						slog.Error("Recovered from panic:", "topic", message.Topic, "offset", message.Offset, "error", r)
						alert.GetClient().SendAlert(newCtx, alert.FromTitleAndMessage(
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

				err := topicHandler.Process(newCtx, message)
				if err != nil {
					slog.Error("failed message process", "topic", message.Topic, "offset", message.Offset, "error", err)
				} else {
					session.MarkMessage(message, "")
				}
			}()

			span.End()
		// Should return when `session.Context()` is done.
		// If not, will raise `ErrRebalanceInProgress` or `read tcp <ip>:<port>: i/o timeout` when kafka rebalance. see:
		// https://github.com/IBM/sarama/issues/1192
		case <-session.Context().Done():
			return nil
		}
	}
}

// NewConsumerMessageCarrier creates a new ConsumerMessageCarrier.
func newConsumerMessageCarrier(msg *sarama.ConsumerMessage) ConsumerMessageCarrier {
	return ConsumerMessageCarrier{msg: msg}
}

// Get retrieves a single value for a given key.
func (c ConsumerMessageCarrier) Get(key string) string {
	for _, h := range c.msg.Headers {
		if h != nil && string(h.Key) == key {
			return string(h.Value)
		}
	}
	return ""
}

// Set sets a header.
func (c ConsumerMessageCarrier) Set(key, val string) {
	// Ensure uniqueness of keys
	for i := 0; i < len(c.msg.Headers); i++ {
		if c.msg.Headers[i] != nil && string(c.msg.Headers[i].Key) == key {
			c.msg.Headers = append(c.msg.Headers[:i], c.msg.Headers[i+1:]...)
			i--
		}
	}
	c.msg.Headers = append(c.msg.Headers, &sarama.RecordHeader{
		Key:   []byte(key),
		Value: []byte(val),
	})
}

// Keys returns a slice of all key identifiers in the carrier.
func (c ConsumerMessageCarrier) Keys() []string {
	out := make([]string, len(c.msg.Headers))
	for i, h := range c.msg.Headers {
		out[i] = string(h.Key)
	}
	return out
}
