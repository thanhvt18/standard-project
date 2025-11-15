package http_log

import (
	"github.com/go-resty/resty/v2"
	"log"
)

func WrapMiddlewareLog(client *resty.Client) *resty.Client {
	// Middleware to log request details
	client.OnBeforeRequest(func(c *resty.Client, req *resty.Request) error {
		log.Printf("Request URL: %s\nMethod: %s\nHeaders: %v\nBody: %s\n",
			req.URL, req.Method, req.Header, req.Body)
		return nil
	})

	// Middleware to log response details
	client.OnAfterResponse(func(c *resty.Client, resp *resty.Response) error {
		log.Printf("Response Status: %d\nHeaders: %v\nBody: %s\n",
			resp.StatusCode(), resp.Header(), resp.String())
		return nil
	})

	return client
}
