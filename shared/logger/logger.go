package logger

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5/tracelog"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
)

type LoggerConfig struct {
	ServiceName string
	Environment string
	LogLevel    string
}

func NewLogger(cfg LoggerConfig) zerolog.Logger {
	var logLevel zerolog.Level

	switch cfg.LogLevel {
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

	if cfg.Environment == "production" {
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
		Str("service", cfg.ServiceName).
		Str("environment", cfg.Environment).
		Logger()

	if cfg.Environment != "production" {
		logger = logger.With().Stack().Logger()
	}

	return logger
}

type PgxLogger struct {
	log *zerolog.Logger
}

func NewPgxLogger(log *zerolog.Logger) *PgxLogger {
	return &PgxLogger{
		log: log,
	}
}
func (l *PgxLogger) Log(
	ctx context.Context,
	level tracelog.LogLevel,
	msg string,
	data map[string]any,
) {

	var event *zerolog.Event

	switch level {

	case tracelog.LogLevelError:
		event = l.log.Error()

	case tracelog.LogLevelWarn:
		event = l.log.Warn()

	case tracelog.LogLevelInfo:
		event = l.log.Info()

	default:
		event = l.log.Debug()
	}

	event.
		Str("component", "postgres").
		Fields(data).
		Msg(msg)
}
