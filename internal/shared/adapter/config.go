package adapter

type (
	Config struct {
		Alert Alert `json:"alert" mapstructure:"alert"`
	}

	Alert struct {
		Enable bool   `json:"enable" mapstructure:"enable"`
		Url    string `json:"url" mapstructure:"url"`
	}
)
