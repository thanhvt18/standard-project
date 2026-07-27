package gconsumer

// SIGUSR1 toggle the pause/resume consumption
import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"

	"comx.com/golang-base-project/configs"
	"comx.com/golang-base-project/library/gkafka"
	"github.com/IBM/sarama"
	"github.com/sagikazarmark/slog-shim"
	"golang.org/x/exp/maps"
)

type (
	GConsumerGroup struct {
		sarama.ConsumerGroup
		consumerGroupName string
		topicHandlers     map[string]TopicHandler
	}
)

func NewConsumerGroup(cfg gkafka.KafkaConfig, topicsHandler map[string]TopicHandler) GConsumerGroup {
	if !cfg.Enabled {
		log.Println("Kafka is not enabled")
		return GConsumerGroup{}
	}
	slog.Info("Starting a new Sarama consumer")

	version, err := sarama.ParseKafkaVersion(cfg.Version)
	if err != nil {
		log.Panicf("Error parsing Kafka version: %v", err)
	}

	config := sarama.NewConfig()
	config.Version = version
	config.Consumer.Offsets.AutoCommit.Enable = cfg.Consumer.OffsetsAutoCommit
	config.Consumer.Offsets.AutoCommit.Interval = cfg.Consumer.OffsetsAutoCommitInterval
	config.Consumer.Fetch.Min = cfg.Consumer.FetchMin
	config.Consumer.Fetch.Default = cfg.Consumer.FetchDefault
	config.Consumer.Fetch.Max = cfg.Consumer.FetchMax
	config.Consumer.Return.Errors = cfg.Consumer.ReturnErrors
	if cfg.Consumer.Oldest {
		config.Consumer.Offsets.Initial = sarama.OffsetOldest
	}

	client, err := sarama.NewConsumerGroup(strings.Split(cfg.Brokers, ","), cfg.Consumer.Group, config)
	if err != nil {
		log.Panicf("Error creating consumer group client: %v", err)
	}

	return GConsumerGroup{client, cfg.Consumer.Group, topicsHandler}
}

func (c GConsumerGroup) StartConsumeMessage(cfg configs.Config) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("!!!Recovered from panic", "error", r)

			buf := make([]byte, 2048)
			buf = buf[:runtime.Stack(buf, false)]
			slog.Error("Stack trace:", "trace", buf)

			_, file, line, ok := runtime.Caller(3)
			if ok {
				slog.Error("Panic occurred", "in file", file, "at line", line)
			}
		}
	}()

	go func() {
		for err := range c.Errors() {
			slog.Error("have problem in consume process", "error", err)
		}
	}()

	slog.Info("starting consume", "topics", maps.Keys(c.topicHandlers))
	keepRunning := true
	consumptionIsPaused := false

	handler := newGOtelConsumerGroupHandler(GConsumerGroupHandler{
		consumerGroupName: c.consumerGroupName,
		ready:             make(chan bool),
		topicHandlers:     c.topicHandlers,
	})

	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			// `Consume` should be called inside an infinite loop, when a
			// server-side rebalance happens, the consumer session will need to be
			// recreated to get the new claims
			if err := c.Consume(ctx, maps.Keys(c.topicHandlers), handler); err != nil {
				if errors.Is(err, sarama.ErrClosedConsumerGroup) {
					slog.Info("ErrClosedConsumerGroup")
					return
				}
				slog.Error("Error from consumer", "error", err)
			}
			// check if context was cancelled, signaling that the consumer should stop
			if ctx.Err() != nil {
				return
			}
			handler.ready = make(chan bool)
		}
	}()

	<-handler.ready // Await till the consumer has been set up
	slog.Info("Sarama consumer up and running!...")

	sigusr1 := make(chan os.Signal, 1)
	signal.Notify(sigusr1, syscall.SIGUSR1)
	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, syscall.SIGINT, syscall.SIGTERM)

	for keepRunning {
		select {
		case <-ctx.Done():
			slog.Info("terminating: context cancelled")
			keepRunning = false
		case <-sigterm:
			slog.Info("terminating: via signal")
			keepRunning = false
		case <-sigusr1:
			toggleConsumptionFlow(c, &consumptionIsPaused)
		}
	}
	cancel()
	wg.Wait()
	if err := c.Close(); err != nil {
		slog.Error("Error closing client", "error", err)
	}
}

func toggleConsumptionFlow(client sarama.ConsumerGroup, isPaused *bool) {
	if *isPaused {
		client.ResumeAll()
		slog.Info("Resuming consumption")
	} else {
		client.PauseAll()
		slog.Info("Pausing consumption")
	}

	*isPaused = !*isPaused
}
