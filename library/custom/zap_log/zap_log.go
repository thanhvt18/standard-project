package zap_log

import (
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Level for log
type Level int

const (
	TraceIdZapField = "traceID"
	SpanIdZapField  = "spanID"
)

const (
	_ = iota
	// Debug level
	Debug Level = iota + 1
	// Info level
	Info
	// Warn level
	Warn
	// Error level
	Error
	//DPanic level
	DPanic
	//Panic level
	Panic
	//Fatal level
	Fatal
)

// Config holding log config
type Config struct {
	Level    string `json:"level"`
	Mode     string `json:"mode"`
	Encoding string `json:"encoding"`
}

// DefaultConfig of logger, should set default mode to production to avoid mistake
func DefaultConfig() Config {
	return Config{
		Mode: "production",
	}
}

type levelMap map[string]zapcore.Level

func (lm levelMap) get(level string) (zapcore.Level, bool) {
	if lvl, ok := lm[strings.ToLower(level)]; ok {
		return lvl, ok
	}
	return zapcore.InfoLevel, false
}

var zapLevelMap = levelMap{
	"debug":  zap.DebugLevel,
	"info":   zap.InfoLevel,
	"warn":   zap.WarnLevel,
	"error":  zap.ErrorLevel,
	"dpanic": zap.DPanicLevel,
	"panic":  zap.PanicLevel,
	"fatal":  zap.FatalLevel,
}

func (c Config) Build(opts ...zap.Option) (*zap.Logger, error) {
	encoderConfig := zap.NewProductionEncoderConfig()
	if c.Mode == "development" {
		encoderConfig = zap.NewDevelopmentEncoderConfig()
	}
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	customEncoder := NewCustomEncoder(encoderConfig, c.Encoding)

	level := zap.NewAtomicLevelAt(zap.InfoLevel)
	if lvl, ok := zapLevelMap.get(c.Level); ok {
		level = zap.NewAtomicLevelAt(lvl)
	}
	core := zapcore.NewCore(customEncoder,
		zapcore.AddSync(os.Stdout),
		level)

	logger := zap.New(core, opts...)

	zap.ReplaceGlobals(logger)

	return logger, nil
}
