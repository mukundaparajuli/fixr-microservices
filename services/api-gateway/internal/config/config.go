package config

import (
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	_ "github.com/joho/godotenv/autoload"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"
)

type Config struct {
	Primary  Primary  `koanf:"primary" validate:"required"`
	Server   Server   `koanf:"server" validate:"required"`
	Database Database `koanf:"database" validate:"required"`
}

type Primary struct {
	Env string `koanf:"env" validate:"required"`
}

type Server struct {
	Port               int      `koanf:"port" validate:"required"`
	ReadTimeout        int      `koanf:"read_timeout" validate:"required"`
	WriteTimeout       int      `koanf:"write_timeout" validate:"required"`
	IdleTimeout        int      `koanf:"idle_timeout" validate:"required"`
	CorsAllowedOrigins []string `koanf:"cors_allowed_origins" validate:"required"`
}

type Database struct {
	Host            string `koanf:"host" validate:"required"`
	Port            int    `koanf:"port" validate:"required"`
	User            string `koanf:"user" validate:"required"`
	Password        string `koanf:"password" validate:"required"`
	Name            string `koanf:"name" validate:"required"`
	SSLMode         string `koanf:"ssl_mode" validate:"required,oneof=disable require verify-full"`
	MaxOpenConns    int    `koanf:"max_open_conns" validate:"required"`
	MaxIdleConns    int    `koanf:"max_idle_conns" validate:"required"`
	ConnMaxLifetime int    `koanf:"conn_max_lifetime" validate:"required"`
}

func LoadConfig() (*Config, error) {
	logger := zerolog.New(os.Stderr).With().Caller().Logger()

	if err := godotenv.Load(".env.api-gateway"); err != nil {
		logger.Warn().Err(err).Msg("no .env.api-gateway file found, relying on system env")
	}

	k := koanf.New(".")

	err := k.Load(env.Provider(".", env.Opt{
		Prefix: "FIXR_",
		TransformFunc: func(k, v string) (string, any) {
			k = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(k, "FIXR_")), "__", ".")

			if strings.Contains(v, " ") {
				parts := strings.Split(v, " ")
				for i := range parts {
					parts[i] = strings.TrimSpace(parts[i])
				}
				return k, parts
			}

			return k, v
		},
	}), nil)

	if err != nil {
		logger.Error().Err(err).Msg("failed to load env config")
		return nil, err
	}

	var cfg Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{
		Tag: "koanf",
	}); err != nil {
		logger.Error().Err(err).Msg("failed to unmarshal config")
		return nil, err
	}

	if err := validator.New().Struct(&cfg); err != nil {
		logger.Error().Err(err).Msg("validation failed")
		return nil, err
	}

	return &cfg, nil
}
