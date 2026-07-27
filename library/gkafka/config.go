package gkafka

import (
	"time"

	"comx.com/golang-base-project/internal/shared/constant"
	"github.com/IBM/sarama"
)

type (
	KafkaConfig struct {
		Enabled  bool                `json:"enabled" mapstructure:"enabled"`
		Brokers  string              `json:"brokers" mapstructure:"brokers"`
		Version  string              `json:"version" mapstructure:"version"`
		Verbose  bool                `json:"verbose" mapstructure:"verbose"`
		Consumer KafkaConsumerConfig `json:"consumer" mapstructure:"consumer"`
		Producer KafkaProducerConfig `json:"producer" mapstructure:"producer"`
	}

	KafkaConsumerConfig struct {
		Group                     string        `json:"group" mapstructure:"group"`
		Oldest                    bool          `json:"oldest" mapstructure:"oldest"`
		OffsetsAutoCommit         bool          `json:"offsets_auto_commit" mapstructure:"offsets_auto_commit"`
		OffsetsAutoCommitInterval time.Duration `json:"offsets_auto_commit_interval" mapstructure:"offsets_auto_commit_interval"`
		FetchMin                  int32         `json:"fetch_min" mapstructure:"fetch_min"`
		FetchDefault              int32         `json:"fetch_default" mapstructure:"fetch_default"`
		FetchMax                  int32         `json:"fetch_max" mapstructure:"fetch_max"`
		ReturnErrors              bool          `json:"return_errors" mapstructure:"return_errors"`
	}

	KafkaProducerConfig struct {
		// TODO: more config here
	}
)

func DefaultConfig() KafkaConfig {
	defaultCfg := sarama.NewConfig()
	return KafkaConfig{
		Enabled: true,
		Brokers: "localhost:9092",
		Version: "2.1.0",
		Verbose: false,
		Consumer: KafkaConsumerConfig{
			Group:                     constant.SERVICE_NAME,
			Oldest:                    false,
			OffsetsAutoCommit:         false,
			OffsetsAutoCommitInterval: defaultCfg.Consumer.Offsets.AutoCommit.Interval,
			FetchMin:                  defaultCfg.Consumer.Fetch.Min,
			FetchDefault:              defaultCfg.Consumer.Fetch.Default,
			FetchMax:                  defaultCfg.Consumer.Fetch.Max,
			ReturnErrors:              true,
		},
		Producer: KafkaProducerConfig{},
	}
}
