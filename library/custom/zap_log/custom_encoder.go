package zap_log

import (
	"go.uber.org/zap/buffer"
	"go.uber.org/zap/zapcore"
)

var rejectFields = []string{"Authorization", "authorization",
	"secret", "Secret",
	"Token", "token",
	"ApiKey", "apiKey", "api-key", "api_key",
	"Password", "password",
	"Email", "email",
	"Phone", "phone",
	"IdentifyNumber", "identifyNumber", "identify-number", "identify_number",
}

type CustomEncoder struct {
	zapcore.Encoder
	encoding string // json, console
	cfg      zapcore.EncoderConfig
}

func NewCustomEncoder(config zapcore.EncoderConfig, encoding string) zapcore.Encoder {
	if "json" == encoding {
		return &CustomEncoder{zapcore.NewJSONEncoder(config), encoding, config}
	}
	return &CustomEncoder{zapcore.NewConsoleEncoder(config), encoding, config}
}

func (e CustomEncoder) Clone() zapcore.Encoder {
	return CustomEncoder{
		Encoder: e.Encoder.Clone(),
		cfg:     e.cfg,
	}
}

func (e CustomEncoder) EncodeEntry(
	entry zapcore.Entry,
	fields []zapcore.Field,
) (*buffer.Buffer, error) {
	filtered := make([]zapcore.Field, 0, len(fields))

	if entry.Level == zapcore.DebugLevel {
		return e.Encoder.EncodeEntry(entry, filtered)
	}

	for _, field := range fields {
		for _, rejectField := range rejectFields {
			if field.Key == rejectField {
				field.String = "******"
				field.Interface = "******"
			}
		}

		filtered = append(filtered, field)
	}

	return e.Encoder.EncodeEntry(entry, filtered)
}

//const emailFindPattern = `[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`
//
//const identifyNumberFindPattern = `\b((\d{9})|(\d{12}))\b`
//const identifyNumberMaskPattern = `(?<=^.).*(?=.{4}$)`
//
//const otpFindPattern = `\b(\d{6})\b`
//const otpMaskPattern = `(\\d)\\d{3}(\\d{2})`
//
//const passwordFindPattern = `(?i)((?:password)(?::|=| =|)(?:\s*)[A-Za-z0-9@$!%*?&.;<>]+)`
//
//const phoneFindPattern = `\b(\+?84|0)(\d{9})\b`
//const phoneMaskPattern = `(\+?\d{2,3})\d{4}(\d{4})`
