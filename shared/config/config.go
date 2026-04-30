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
	Primary Primary `koanf:"primary" validate:"required"`
}

type Primary struct {
	Env      string `koanf:"env" validate:"required"`
	LogLevel string `koanf:"log_level" validate:"required,oneof=debug info warn error"`
}

func LoadConfig() (*Config, error) {
	logger := zerolog.New(os.Stderr).With().Caller().Logger()

	if err := godotenv.Load(".env"); err != nil {
		logger.Warn().Err(err).Msg("no .env file found, relying on system env")
	}

	k := koanf.New(".")

	err := k.Load(env.Provider(".", env.Opt{
		Prefix: "FIXR_",
		TransformFunc: func(k, v string) (string, any) {
			k = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(k, "FIXR_")), "__", ".")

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
