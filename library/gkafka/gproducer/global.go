package gproducer

import (
	"gimo.com/golang-base-project/library/gkafka"
	"log"
	"log/slog"
	"sync"
	"sync/atomic"
)

var (
	globalProducer = atomic.Value{}

	delegateProducerOne sync.Once
)

func SetupProducer(cfg gkafka.KafkaConfig) {
	slog.Info("Setup a new Sarama producer")
	delegateProducerOne.Do(func() {
		producer := NewGOtelProducer(*NewProducer(cfg))
		globalProducer.Store(producer)
	})
}

func GetProducer() *GOtelProducer {
	producer, ok := globalProducer.Load().(*GOtelProducer)
	if !ok {
		log.Panic("Not setup kafka producer client")
	}
	return producer
}

func CloseProducer() error {
	slog.Info("Closing Sarama producer")
	return GetProducer().Close()
}
