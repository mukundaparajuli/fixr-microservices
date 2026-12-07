package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
	"github.com/mukundaparajuli/fixr/shared/config"
	"github.com/rs/zerolog"
)

type Config struct {
	config.Primary

	Service  Service  `koanf:"service" validate:"required"`
	Server   Server   `koanf:"server" validate:"required"`
	Database Database `koanf:"database" validate:"required"`
	Services Services `koanf:"services" validate:"required"`
}

type Service struct {
	ServiceName string `koanf:"service_name" validate:"required"`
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

type Services struct {
	AuthServiceURL     string `koanf:"auth_service_url" validate:"required,url"`
	RequestsServiceURL string `koanf:"requests_service_url" validate:"required,url"`
	PaymentsServiceURL string `koanf:"payments_service_url" validate:"required,url"`
}

func LoadConfig() (*Config, error) {
	logger := zerolog.New(os.Stderr).With().Caller().Logger()

	_, err := config.LoadConfig()
	if err != nil {
		logger.Error().Msg("failed to load root config")
		return nil, fmt.Errorf("failed to load root config: %w", err)
	}

	// Load the service-specific env file. Overload ensures service values take
	// precedence over the shared root .env file.
	if err := config.LoadEnvFile(".env.api-gateway", true); err != nil {
		logger.Warn().Err(err).Msg("no service .env file found, using system env")
	}

	k := koanf.New(".")

	err = k.Load(env.Provider(".", env.Opt{
		Prefix: "FIXR_",
		TransformFunc: func(k, v string) (string, any) {
			k = strings.ToLower(strings.TrimPrefix(k, "FIXR_"))
			k = strings.ReplaceAll(k, "__", ".")

			// convert space-separated values into slice
			if strings.Contains(v, " ") {
				parts := strings.Fields(v)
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
