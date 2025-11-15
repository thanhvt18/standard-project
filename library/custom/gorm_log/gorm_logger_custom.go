package gorm_log

import (
	"context"
	"encoding/json"
	"go.uber.org/zap"
	gorm_logger "gorm.io/gorm/logger"
	"gorm.io/gorm/utils"
	"strconv"
	"time"
)

// Colors
const (
	Reset       = "\033[0m"
	Red         = "\033[31m"
	Green       = "\033[32m"
	Yellow      = "\033[33m"
	Blue        = "\033[34m"
	Magenta     = "\033[35m"
	Cyan        = "\033[36m"
	White       = "\033[37m"
	BlueBold    = "\033[34;1m"
	MagentaBold = "\033[35;1m"
	RedBold     = "\033[31;1m"
	YellowBold  = "\033[33;1m"
)

type Config struct {
	SlowThreshold time.Duration
	Colorful      bool
	LogLevel      gorm_logger.LogLevel
}

var (
	Discard = New(Config{})
	Default = New(Config{
		SlowThreshold: 200 * time.Millisecond,
		LogLevel:      gorm_logger.Warn,
		Colorful:      true,
	})
	Recorder = traceRecorder{Interface: Default, BeginAt: time.Now()}
)

func New(config Config) gorm_logger.Interface {
	var (
		infoStr      = "%s\n[info] "
		warnStr      = "%s\n[warn] "
		errStr       = "%s\n[error] "
		traceStr     = "%s\n[%.3fms] [rows:%v] %s"
		traceWarnStr = "%s %s\n[%.3fms] [rows:%v] %s"
		traceErrStr  = "%s %s\n[%.3fms] [rows:%v] %s"
	)

	if config.Colorful {
		infoStr = Green + "%s\n" + Reset + Green + "[info] " + Reset
		warnStr = BlueBold + "%s\n" + Reset + Magenta + "[warn] " + Reset
		errStr = Magenta + "%s\n" + Reset + Red + "[error] " + Reset
		traceStr = Green + "%s\n" + Reset + Yellow + "[%.3fms] " + BlueBold + "[rows:%v]" + Reset + " %s"
		traceWarnStr = Green + "%s " + Yellow + "%s\n" + Reset + RedBold + "[%.3fms] " + Yellow + "[rows:%v]" + Magenta + " %s" + Reset
		traceErrStr = RedBold + "%s " + MagentaBold + "%s\n" + Reset + Yellow + "[%.3fms] " + BlueBold + "[rows:%v]" + Reset + " %s"
	}

	return &logger{
		Config:       config,
		infoStr:      infoStr,
		warnStr:      warnStr,
		errStr:       errStr,
		traceStr:     traceStr,
		traceWarnStr: traceWarnStr,
		traceErrStr:  traceErrStr,
	}
}

type logger struct {
	Config
	infoStr, warnStr, errStr            string
	traceStr, traceErrStr, traceWarnStr string
}

// LogMode log mode
func (l *logger) LogMode(level gorm_logger.LogLevel) gorm_logger.Interface {
	l.LogLevel = level
	return l
}

// Info print info
func (l logger) Info(ctx context.Context, msg string, data ...interface{}) {

	zapLogger := ExtractCtx(ctx)
	logFields := []zap.Field{
		zap.String("gorm.file", utils.FileWithLineNum()),
		zap.String("gorm.info", msg),
	}

	dataStr, err := json.Marshal(data)
	if err != nil {
		logFields = append(logFields, zap.String("gorm.extra_data", string(dataStr)))
	}

	zapLogger.Info("Gorm Execution INFO", logFields...)
}

// Warn print warn messages
func (l logger) Warn(ctx context.Context, msg string, data ...interface{}) {
	zapLogger := ExtractCtx(ctx)
	logFields := []zap.Field{
		zap.String("gorm.file", utils.FileWithLineNum()),
		zap.String("gorm.warn", msg),
	}

	dataStr, err := json.Marshal(data)
	if err != nil {
		logFields = append(logFields, zap.String("gorm.extra_data", string(dataStr)))
	}

	zapLogger.Info("Gorm Execution WARN", logFields...)
}

// Error print error messages
func (l logger) Error(ctx context.Context, msg string, data ...interface{}) {
	zapLogger := ExtractCtx(ctx)
	logFields := []zap.Field{
		zap.String("gorm.file", utils.FileWithLineNum()),
		zap.String("gorm.error", msg),
	}

	dataStr, err := json.Marshal(data)
	if err != nil {
		logFields = append(logFields, zap.String("gorm.extra_data", string(dataStr)))
	}

	zapLogger.Error("Gorm Execution ERROR", logFields...)
}

// Trace print sql message
func (l logger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	zapLogger := ExtractCtx(ctx)

	if l.LogLevel > gorm_logger.Silent {
		elapsed := time.Since(begin)
		duration := float64(elapsed.Nanoseconds()) / 1e6

		sql, rows := fc()
		logFields := []zap.Field{
			zap.String("gorm.query", sql),
			zap.String("gorm.rows_affected", strconv.FormatInt(rows, 10)),
			zap.Float64p("gorm.duration_ms", &duration),
			zap.String("gorm.file", utils.FileWithLineNum()),
		}

		switch {
		case err != nil && l.LogLevel >= gorm_logger.Error:
			logFields = append(logFields, zap.String("gorm.error", err.Error()))
			zapLogger.Error("Gorm error", logFields...)
		case elapsed > l.SlowThreshold && l.SlowThreshold != 0 && l.LogLevel >= gorm_logger.Warn:
			logFields = append(logFields, zap.Float64("gorm.slow_threshold_ms", float64(l.SlowThreshold.Nanoseconds())/1e6))
			zapLogger.Warn("Gorm slow query", logFields...)
		case l.LogLevel == gorm_logger.Info:
			zapLogger.Info("Gorm info", logFields...)
		}
	}
}

type traceRecorder struct {
	gorm_logger.Interface
	BeginAt      time.Time
	SQL          string
	RowsAffected int64
	Err          error
}

func (l traceRecorder) New() *traceRecorder {
	return &traceRecorder{Interface: l.Interface, BeginAt: time.Now()}
}

func (l *traceRecorder) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	l.BeginAt = begin
	l.SQL, l.RowsAffected = fc()
	l.Err = err
}

const (
	zapFieldContext = "zapLogger"
)

func ExtractCtx(ctx context.Context) *zap.Logger {
	logger := ctx.Value(zapFieldContext)
	if logger == nil {
		return zap.L()
	}

	return logger.(*zap.Logger)
}
