package gproducer

import (
	"context"
	"fmt"
	"strconv"

	"comx.com/golang-base-project/library/tracing"
	"github.com/IBM/sarama"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

type (
	GOtelProducer struct {
		GProducer
		config OtelConfig
	}

	OtelConfig struct {
		TracerProvider trace.TracerProvider
		Propagators    propagation.TextMapPropagator
	}

	ProducerMessageCarrier struct {
		msg *sarama.ProducerMessage
	}
)

func NewGOtelProducer(producer GProducer) *GOtelProducer {
	return &GOtelProducer{
		producer,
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

func (p GOtelProducer) SendMsg(ctx context.Context, topic string, key string, value any) (err error) {
	valueByte, err := jsonInstant.Marshal(value)
	if err != nil {
		return err
	}
	message := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.StringEncoder(string(valueByte)),
	}

	_, span := p.startProducerSpan(ctx, message)
	partition, offset, err := p.SendMessage(message)
	p.endProducerSpan(span, partition, offset, err)
	return err
}

func (p GOtelProducer) SendBatchMsg(ctx context.Context, topic string, keyValue map[string]any) ([]*sarama.ProducerMessage, error) {
	messages := make([]*sarama.ProducerMessage, len(keyValue))
	for key, value := range keyValue {
		valueByte, err := jsonInstant.Marshal(value)
		if err != nil {
			return messages, err
		}
		messages = append(messages, &sarama.ProducerMessage{
			Topic: topic,
			Key:   sarama.StringEncoder(key),
			Value: sarama.StringEncoder(string(valueByte)),
		})
	}

	spans := make([]trace.Span, len(messages))
	for i, msg := range messages {
		_, spans[i] = p.startProducerSpan(ctx, msg)
	}
	err := p.SendMessages(messages)
	for i, span := range spans {
		p.endProducerSpan(span, messages[i].Partition, messages[i].Offset, err)
	}
	return messages, err
}

func (p GOtelProducer) startProducerSpan(ctx context.Context, msg *sarama.ProducerMessage) (context.Context, trace.Span) {
	carrier := newProducerMessageCarrier(msg)
	p.config.Propagators.Inject(ctx, carrier)

	parentSpanContext := p.config.Propagators.Extract(ctx, carrier)

	// Create a span.
	attrs := []attribute.KeyValue{
		semconv.MessagingSystem("kafka"),
		semconv.MessagingDestinationKindTopic,
		semconv.MessagingDestinationName(msg.Topic),
		semconv.MessagingOperationPublish,
	}
	opts := []trace.SpanStartOption{
		trace.WithAttributes(attrs...),
		trace.WithSpanKind(trace.SpanKindProducer),
	}

	spanCtx, err := tracing.StartSpan(parentSpanContext, fmt.Sprintf("%s publish", msg.Topic), opts...)

	return spanCtx, err
}

func (p GOtelProducer) endProducerSpan(span trace.Span, partition int32, offset int64, err error) {
	span.SetAttributes(
		semconv.MessagingMessageID(strconv.FormatInt(offset, 10)),
		semconv.MessagingKafkaDestinationPartition(int(partition)),
	)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

// NewProducerMessageCarrier creates a new ProducerMessageCarrier.
func newProducerMessageCarrier(msg *sarama.ProducerMessage) ProducerMessageCarrier {
	return ProducerMessageCarrier{msg: msg}
}

// Get retrieves a single value for a given key.
func (c ProducerMessageCarrier) Get(key string) string {
	for _, h := range c.msg.Headers {
		if string(h.Key) == key {
			return string(h.Value)
		}
	}
	return ""
}

// Set sets a header.
func (c ProducerMessageCarrier) Set(key, val string) {
	// Ensure uniqueness of keys
	for i := 0; i < len(c.msg.Headers); i++ {
		if string(c.msg.Headers[i].Key) == key {
			c.msg.Headers = append(c.msg.Headers[:i], c.msg.Headers[i+1:]...)
			i--
		}
	}
	c.msg.Headers = append(c.msg.Headers, sarama.RecordHeader{
		Key:   []byte(key),
		Value: []byte(val),
	})
}

// Keys returns a slice of all key identifiers in the carrier.
func (c ProducerMessageCarrier) Keys() []string {
	out := make([]string, len(c.msg.Headers))
	for i, h := range c.msg.Headers {
		out[i] = string(h.Key)
	}
	return out
}
