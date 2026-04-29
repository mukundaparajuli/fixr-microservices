package logger

import (
	"io"
	"os"
	"time"

	"github.com/mukundaparajuli/fixr/shared/config"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
)

func NewLogger(cfg *config.SharedConfig) zerolog.Logger {
	var logLevel zerolog.Level

	switch cfg.Base.LogLevel {
	case "debug":
		logLevel = zerolog.DebugLevel

	case "info":
		logLevel = zerolog.InfoLevel

	case "warn":
		logLevel = zerolog.WarnLevel

	case "error":
		logLevel = zerolog.ErrorLevel

	default:
		logLevel = zerolog.InfoLevel
	}

	zerolog.TimeFieldFormat = time.RFC3339
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack

	var writer io.Writer

	if cfg.Base.Env == "production" {
		writer = os.Stdout
	} else {
		writer = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	logger := zerolog.New(writer).
		Level(logLevel).
		With().
		Timestamp().
		Caller().
		Str("service", cfg.GetServiceName()).
		Str("environment", cfg.Base.Env).
		Logger()

	if cfg.Base.Env != "production" {
		logger = logger.With().Stack().Logger()
	}

	return logger
}
