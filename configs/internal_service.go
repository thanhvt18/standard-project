package configs

import (
	"comx.com/golang-base-project/internal/shared/utils/jsoniter"
)

type (
	InternalService struct {
		Authentication Authentication `json:"authentication" mapstructure:"authentication"`
	}

	Authentication struct {
		OtherService string `json:"other_service" mapstructure:"other_service"` // remove it
		// more service here
	}
)

func (a Authentication) ToMap() map[string]string {
	jsonObj, err := jsoniter.Marshal(a)
	if err != nil {
		return map[string]string{}
	}

	var resultMap map[string]string
	err = jsoniter.Unmarshal(jsonObj, &resultMap)
	if err != nil {
		return map[string]string{}
	}

	return resultMap
}
