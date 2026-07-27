package alert

import (
	"fmt"
	"time"

	"comx.com/golang-base-project/internal/shared/constant"
	"comx.com/golang-base-project/internal/shared/gerror"
)

type Alert struct {
	ActivityTitle string `json:"activityTitle"`
	Service       string `json:"service"`
	SyncAt        string `json:"syncAt"`
	Message       string `json:"message"`
}

func NewAlertV2(activityTitle, service, syncAt, message string) *Alert {
	return &Alert{
		ActivityTitle: activityTitle,
		Service:       service,
		SyncAt:        syncAt,
		Message:       message,
	}
}

func FromInternalException(err error) *Alert {
	return &Alert{
		ActivityTitle: "Internal Server Error",
		Service:       constant.SERVICE_NAME,
		SyncAt:        getFormattedCurrentDateTime(),
		Message:       getTruncatedMessage(err.Error(), 500),
	}
}

func FromComxException(e gerror.GError) *Alert {
	return &Alert{
		ActivityTitle: fmt.Sprintf("%d %s", e.HttpStatus, e.Code),
		Service:       constant.SERVICE_NAME,
		SyncAt:        getFormattedCurrentDateTime(),
		Message:       getTruncatedMessage(e.Message, 500),
	}
}

func FromTitleAndMessage(title, message string) *Alert {
	return &Alert{
		ActivityTitle: title,
		Service:       constant.SERVICE_NAME,
		SyncAt:        getFormattedCurrentDateTime(),
		Message:       getTruncatedMessage(message, 500),
	}
}

func getFormattedCurrentDateTime() string {
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	now := time.Now().In(loc)
	return now.Format("Mon, 02 Jan 2006 15:04:05")
}

func getTruncatedMessage(message string, maxLength int) string {
	if message == "" {
		return ""
	}
	return message[:min(len(message), maxLength)]
}
