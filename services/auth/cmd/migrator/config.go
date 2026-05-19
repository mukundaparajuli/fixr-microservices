package main

import (
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"
)

type Config struct {
	Database Database `koanf:"database"`
}

type Database struct {
	Host     string `koanf:"host"`
	Port     string `koanf:"port"`
	User     string `koanf:"user"`
	Password string `koanf:"password"`
	Name     string `koanf:"name"`
	SSLMode  string `koanf:"ssl_mode"`
}

func LoadConfig() (*Config, error) {
	logger := zerolog.New(os.Stderr).With().Caller().Logger()

	if err := godotenv.Load(".env.auth-service"); err != nil {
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
