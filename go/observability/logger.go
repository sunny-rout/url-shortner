package observability

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

// InitLogger sets up Zap for the environment.
// Development: human-readable colored output
// Production:  JSON output (ingested by log aggregators like ELK, Datadog)
func InitLogger(env string) error {
	var err error

	if env == "production" {
		// JSON format — structured, machine-parseable
		cfg := zap.NewProductionConfig()
		cfg.EncoderConfig.TimeKey = "timestamp"
		cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		Log, err = cfg.Build()
	} else {
		// Human-readable colored format for local development
		Log, err = zap.NewDevelopment()
	}

	if err != nil {
		return err
	}

	// Replace Go's standard logger with Zap
	zap.ReplaceGlobals(Log)
	return nil
}

// Sync flushes any buffered log entries.
// Always call this on shutdown.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
