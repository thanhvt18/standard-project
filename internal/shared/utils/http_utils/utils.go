package http_utils

import (
	"bytes"
	"fmt"
	"net/http"
	"net/url"

	"comx.com/golang-base-project/internal/shared/utils/jsoniter"
)

func NewPostHttpRequest(url string, data interface{}) (*http.Request, error) {
	// Marshal the data into JSON
	jsonData, err := jsoniter.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("error marshalling JSON: %v", err)
	}

	// Create a new POST request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	// Set the content type to application/json
	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

func NewHTTPRequest(urlStr, method string, requestBody any, headers map[string]string, params map[string]any) (*http.Request, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %v", err)
	}

	q := u.Query()
	if params != nil {
		for key, value := range params {
			q.Set(key, fmt.Sprintf("%v", value))
		}
	}
	u.RawQuery = q.Encode()

	var reqBody []byte
	if requestBody != nil {
		reqBody, err = jsoniter.Marshal(requestBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %v", err)
		}
	}

	req, err := http.NewRequest(method, u.String(), bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request object: %v", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if headers != nil {
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}

	return req, nil
}

func IsOkStatus(code int) bool {
	return code >= 200 && code <= 299
}
