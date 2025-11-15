package configs

import (
	"bytes"
	"encoding/json"
	"gimo.com/golang-base-project/internal/shared/constant"
	"github.com/pkg/errors"
	"github.com/spf13/viper"
	"strings"
	"sync"
)

var (
	globalConfig = Config{}

	delegateConfigOne sync.Once
)

func GetConfig() Config {
	return globalConfig
}

// Load system env config
func Load() (Config, error) {

	c := loadDefaultConfig()
	configBuffer, err := json.Marshal(c)
	if err != nil {
		return Config{}, err
	}

	viper.SetEnvPrefix(constant.COMPANY)
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	if err = viper.ReadConfig(bytes.NewBuffer(configBuffer)); err != nil {
		return Config{}, errors.Wrap(err, "error read config default")
	}
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "__"))

	err = viper.Unmarshal(c)
	if err != nil {
		return *c, err
	}

	delegateConfigOne.Do(func() {
		globalConfig = *c
	})

	return *c, err
}
