package safe_goroutine

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"

	"comx.com/golang-base-project/internal/shared/adapter/alert"
)

func Run(ctx context.Context, doFunc func(ctx context.Context), title string) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("Recovered from panic:", "error", r)
			alert.GetClient().SendAlert(ctx, alert.FromTitleAndMessage(title,
				fmt.Sprintf("Recovered from panic: %v", r)))

			buf := make([]byte, 2048)
			buf = buf[:runtime.Stack(buf, false)]
			slog.Error("Stack trace:", "trace", buf)

			_, file, line, ok := runtime.Caller(3)
			if ok {
				slog.Error("Panic occurred", "in file", file, "at line", line)
			}
		}
	}()

	doFunc(ctx)
}
