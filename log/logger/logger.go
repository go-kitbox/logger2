package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var AtomicLevel = zap.NewAtomicLevel()

func Init(level string) *zap.Logger {

	switch level {
	case "debug":
		AtomicLevel.SetLevel(zap.DebugLevel)
	case "info":
		AtomicLevel.SetLevel(zap.InfoLevel)
	case "warn":
		AtomicLevel.SetLevel(zap.WarnLevel)
	case "error":
		AtomicLevel.SetLevel(zap.ErrorLevel)
	default:
		AtomicLevel.SetLevel(zap.WarnLevel)
	}

	config := zap.NewProductionEncoderConfig()

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(config),
		zapcore.AddSync(zapcore.Lock(os.Stdout)),
		AtomicLevel,
	)

	return zap.New(core)
}

func SetLevel(level string) {

	switch level {
	case "debug":
		AtomicLevel.SetLevel(zap.DebugLevel)
	case "info":
		AtomicLevel.SetLevel(zap.InfoLevel)
	case "warn":
		AtomicLevel.SetLevel(zap.WarnLevel)
	case "error":
		AtomicLevel.SetLevel(zap.ErrorLevel)
	}
}
