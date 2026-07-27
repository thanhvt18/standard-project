package http_log

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"comx.com/golang-base-project/internal/shared/utils/zaplog_util"
	"comx.com/golang-base-project/library/tracing"
	"github.com/gin-gonic/gin"
)

// HttpClient is a custom HTTP client that logs request and response data
type HttpClient struct {
	*http.Client
}

// NewLoggingClient creates a new HttpClient
func NewLoggingClient(client *http.Client) *HttpClient {
	return &HttpClient{
		Client: client,
	}
}

// Do sends an HTTP request and logs the request and response data
func (c *HttpClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	logger := zaplog_util.Extract(ctx)

	spanCtx := ctx
	if ginCtx, ok := ctx.(*gin.Context); ok {
		spanCtx = ginCtx.Request.Context()
	}
	spanCtx, span := tracing.StartSpan(spanCtx, "net/http client")
	defer span.End()
	var traceID, spanId = tracing.GetSpan(spanCtx)
	req.Header.Set("traceparent", fmt.Sprintf("00-%s-%s-01", traceID, spanId))

	if strings.Contains(strings.Join(req.Header.Values("Content-Type"), ", "), "application") {
		requestDump, unHandleErr := io.ReadAll(req.Body)
		if unHandleErr == nil {
			logger.Info(fmt.Sprintf("===request begin===  | URI: %s | Method: %s | Headers: %s | Request body: %s | ===request end===",
				req.URL,
				req.Method,
				req.Header,
				string(requestDump),
			))
		}
		// Restore the request body so it can be read again in the handler
		req.Body = io.NopCloser(bytes.NewBuffer(requestDump))
	}

	// Send the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}

	// Log response
	responseDump, unHandleErr := io.ReadAll(resp.Body)
	if unHandleErr == nil {
		logger.Info(fmt.Sprintf("===response begin=== | Status code: %s | Status text: %s | Headers: %s | Response body: %s | ===response end===",
			resp.StatusCode,
			resp.Status,
			resp.Header,
			string(responseDump)))
	}

	// Restore the response body so it can be read again
	resp.Body = io.NopCloser(bytes.NewBuffer(responseDump))

	return resp, nil
}
