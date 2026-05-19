package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"

	"github.com/mukundaparajuli/fixr/requests/internal/config"
	sharedLogger "github.com/mukundaparajuli/fixr/shared/logger"

	"github.com/rs/zerolog"
)

type Database struct {
	Pool *pgxpool.Pool
	log  *zerolog.Logger
}

const DatabasePingTimeout = 10 * time.Second

func New(
	cfg *config.Config,
	log *zerolog.Logger,
) (*Database, error) {

	hostPort := net.JoinHostPort(
		cfg.Database.Host,
		strconv.Itoa(cfg.Database.Port),
	)

	encodedPassword := url.QueryEscape(cfg.Database.Password)

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=%s",
		cfg.Database.User,
		encodedPassword,
		hostPort,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	pgxConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse pgx config: %w", err)
	}

	// connection pool tuning
	pgxConfig.MaxConns = 20
	pgxConfig.MinConns = 5
	pgxConfig.MaxConnLifetime = time.Hour
	pgxConfig.MaxConnIdleTime = 30 * time.Minute

	// enable SQL logging only in local
	if cfg.Primary.Env == "local" {
		pgxLogger := sharedLogger.NewPgxLogger(log)

		pgxConfig.ConnConfig.Tracer = &tracelog.TraceLog{
			Logger:   pgxLogger,
			LogLevel: tracelog.LogLevelDebug,
		}
	}

	ctx := context.Background()

	pool, err := pgxpool.NewWithConfig(ctx, pgxConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create pgx pool: %w", err)
	}

	// ping the database to verify connection
	ctx, cancel := context.WithTimeout(ctx, DatabasePingTimeout)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info().
		Str("host", cfg.Database.Host).
		Int("port", cfg.Database.Port).
		Str("name", cfg.Database.Name).
		Msg("connected to database successfully")

	return &Database{
		Pool: pool,
		log:  log,
	}, nil
}

func (db *Database) Close() {
	db.Pool.Close()
	db.log.Info().Msg("database connection pool closed")
}
