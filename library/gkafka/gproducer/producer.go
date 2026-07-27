package gproducer

import (
	"context"
	"log"
	"log/slog"
	"strings"

	"comx.com/golang-base-project/library/gkafka"
	"github.com/IBM/sarama"
	jsonLib "github.com/json-iterator/go"
)

type (
	GProducer struct {
		sarama.SyncProducer
	}
)

func NewProducer(cfg gkafka.KafkaConfig) *GProducer {
	if !cfg.Enabled {
		return nil
	}

	slog.Info("Starting a new Sarama producer")

	version, err := sarama.ParseKafkaVersion(cfg.Version)
	if err != nil {
		log.Panicf("Error parsing Kafka version: %v", err)
	}

	config := sarama.NewConfig()
	config.Version = version
	config.Producer.Retry.Max = 3
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Idempotent = true
	config.Net.MaxOpenRequests = 1
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer(strings.Split(cfg.Brokers, ","), config)
	if err != nil {
		log.Panicf("Error creating kafka producer client: %v", err)
	}

	return &GProducer{producer}
}

var jsonInstant = jsonLib.ConfigCompatibleWithStandardLibrary

func (p GProducer) SendMsg(ctx context.Context, topic string, key string, value any) (partition int32, offset int64, err error) {
	valueByte, err := jsonInstant.Marshal(value)
	if err != nil {
		return 0, 0, err
	}
	message := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.StringEncoder(string(valueByte)),
	}
	return p.SendMessage(message)
}

func (p GProducer) SendBatchMsg(ctx context.Context, topic string, keyValue map[string]any) ([]*sarama.ProducerMessage, error) {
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
	return messages, p.SyncProducer.SendMessages(messages)
}
