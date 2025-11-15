package jsoniter

import jsonLib "github.com/json-iterator/go"

var jsonInstant = jsonLib.ConfigCompatibleWithStandardLibrary

func Marshal(data any) ([]byte, error) {
	return jsonInstant.Marshal(data)
}

func Unmarshal(data []byte, v any) error {
	return jsonInstant.Unmarshal(data, v)
}
