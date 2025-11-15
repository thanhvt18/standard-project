package helloworld

import "log/slog"

type (
	HelloWordJob struct {
	}
)

func (j HelloWordJob) Handle() {
	slog.Info("hello world")
}
