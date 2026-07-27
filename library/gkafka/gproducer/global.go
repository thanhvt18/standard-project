package gproducer

import (
	"log"
	"log/slog"
	"sync"
	"sync/atomic"

	"comx.com/golang-base-project/library/gkafka"
)

var (
	globalProducer = atomic.Value{}

	delegateProducerOne sync.Once
)

func SetupProducer(cfg gkafka.KafkaConfig) {
	if !cfg.Enabled {
		return
	}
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
	producer, ok := globalProducer.Load().(*GOtelProducer)
	if !ok {
		log.Println("Not setup kafka producer client")
		return nil
	}
	return producer.Close()
}
