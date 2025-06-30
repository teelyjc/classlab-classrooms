package logger

import (
	"github.com/teelyjc/classlab-students-platform/internal/constants"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func init() {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:          "T",
		CallerKey:        "C",
		LevelKey:         "L",
		MessageKey:       "M",
		EncodeTime:       zapcore.RFC3339TimeEncoder,
		EncodeLevel:      zapcore.CapitalColorLevelEncoder,
		LineEnding:       zapcore.DefaultLineEnding,
		ConsoleSeparator: " ",
	}

	config := zap.Config{
		Level:             zap.NewAtomicLevelAt(zap.DebugLevel),
		Development:       constants.IsDevelopment,
		DisableStacktrace: false,
		EncoderConfig:     encoderConfig,
		Encoding:          "console",
		OutputPaths:       []string{"stderr"},
		ErrorOutputPaths:  []string{"stderr"},
	}

	logger := zap.Must(config.Build())
	zap.ReplaceGlobals(logger)
}
