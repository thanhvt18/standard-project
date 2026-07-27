package configs

import (
	"comx.com/golang-base-project/internal/shared/adapter"
	"comx.com/golang-base-project/internal/shared/constant"
	"comx.com/golang-base-project/library/custom/zap_log"
	"comx.com/golang-base-project/library/gdatabase"
	"comx.com/golang-base-project/library/gkafka"
	"comx.com/golang-base-project/library/tracing"
)

type (
	Config struct {
		MySQL           gdatabase.MySQLConfig `json:"mysql" mapstructure:"mysql"`
		Server          Server                `json:"server" mapstructure:"server"`
		MigrationFolder string                `json:"migration_folder" mapstructure:"migration_folder"`
		Log             zap_log.Config        `json:"log" mapstructure:"log"`
		Trace           tracing.Config        `json:"trace" mapstructure:"trace"`
		InternalService InternalService       `json:"internal_service" mapstructure:"internal_service"`
		Kafka           gkafka.KafkaConfig    `json:"kafka" mapstructure:"kafka"`
		KafkaTopic      KafkaTopic            `json:"kafka_topic"  mapstructure:"kafka_topic"`
		JobName         string                `json:"job_name" mapstructure:"job_name"`
		Adapter         adapter.Config        `json:"adapter" mapstructure:"adapter"`
	}

	Server struct {
		Name    string `json:"name" mapstructure:"name"`
		Port    int64  `json:"port" mapstructure:"port"`
		Version string `json:"version" mapstructure:"version"`
	}

	KafkaTopic struct {
		Hello string `json:"hello" mapstructure:"hello"`
		Hi    string `json:"hi" mapstructure:"hi"`
	}
)

func loadDefaultConfig() *Config {
	return &Config{
		MySQL:           gdatabase.MySQLDefaultConfig(),
		MigrationFolder: "file://internal/migrations",
		Server: Server{
			Name:    constant.SERVICE_NAME,
			Port:    8080,
			Version: "1.0.0",
		},
		Log:             zap_log.DefaultConfig(),
		Trace:           tracing.DefaultConfig(),
		InternalService: InternalService{},
		Kafka:           gkafka.DefaultConfig(),
		JobName:         "hello-world",
		KafkaTopic: KafkaTopic{
			Hi:    "hi",
			Hello: "hello_world",
		},
	}
}
