package tracing

type (
	Config struct {
		Host string `json:"host" mapstructure:"host"`
		Port string `json:"port" mapstructure:"port"`
		Path string `json:"path" mapstructure:"path"`
	}
)

func DefaultConfig() Config {
	return Config{
		Host: "http://grafana-agent-traces.grafana-agent",
		Port: "4318",
		Path: "/v1/traces",
	}
}
