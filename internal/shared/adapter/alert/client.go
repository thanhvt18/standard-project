package alert

import (
	"context"
	"gimo.com/golang-base-project/configs"
	"gimo.com/golang-base-project/internal/shared/adapter"
	"gimo.com/golang-base-project/internal/shared/adapter/middleware/http_log"
	"gimo.com/golang-base-project/internal/shared/utils/http_utils"
	"gimo.com/golang-base-project/internal/shared/utils/zaplog_util"
	"go.uber.org/zap"
	"net/http"
	"sync"
	"sync/atomic"
)

type (
	Client struct {
		Url        string
		enable     bool
		httpClient adapter.HttpClient
	}
)

var (
	globalAlert = atomic.Value{}

	delegateAlertOne sync.Once
)

func InitAlertClient() {
	cfg := configs.GetConfig()

	delegateAlertOne.Do(func() {
		globalAlert.Store(Client{
			Url:        cfg.Adapter.Alert.Url,
			enable:     cfg.Adapter.Alert.Enable,
			httpClient: http_log.NewLoggingClient(http.DefaultClient),
		})
	})
}

func GetClient() Client {
	alertClient, ok := globalAlert.Load().(Client)
	if ok {
		return alertClient
	}
	return Client{}
}

func (c Client) SendAlert(ctx context.Context, message *Alert) {
	if !c.enable {
		return
	}

	logger := zaplog_util.Extract(ctx)

	req, err := http_utils.NewPostHttpRequest(c.Url, message)
	if err != nil {
		logger.Error("error NewHttpRequest", zap.Error(err))
		return
	}

	_, err = c.httpClient.Do(ctx, req)
	if err != nil {
		logger.Error("send alert failed", zap.Error(err))
	}
}
