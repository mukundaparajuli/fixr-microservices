package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"
)

type SharedConfig struct {
	Base Base `koanf:"base" validate:"required"`
}

type Base struct {
	Env         string `koanf:"env" validate:"required"`
	ServiceName string `koanf:"service_name"`
	LogLevel    string `koanf:"log_level" validate:"required,oneof=debug info warn error"`
}

// SetServiceName sets the service name for this configuration
// If not set via environment variable, services should call this before using the config
func (c *SharedConfig) SetServiceName(name string) {
	if c.Base.ServiceName == "" {
		c.Base.ServiceName = name
	}
}

func (c *SharedConfig) GetServiceName() string {
	if c.Base.ServiceName == "" {
		return "app"
	}
	return c.Base.ServiceName
}

var k *koanf.Koanf

func init() {
	_ = godotenv.Load(".env.local")

	k = koanf.New(".")

	err := k.Load(env.Provider("", env.Opt{
		Prefix: "FIXR_",
		TransformFunc: func(key, val string) (string, interface{}) {
			key = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(key, "FIXR_")), "_", ".")

			if strings.Contains(val, " ") {
				return key, strings.Split(val, " ")
			}

			return key, val
		},
	}), nil)

	if err != nil {
		logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).With().Timestamp().Logger()
		logger.Fatal().Err(err).Msg("failed to load environment variables")
	}

	allKeys := k.Keys()
	if len(allKeys) == 0 {
		fmt.Fprintln(os.Stderr, "⚠️  WARNING: No environment variables loaded by koanf")
		fmt.Fprintln(os.Stderr, "Available environment variables starting with FIXR_:")
		for _, env := range os.Environ() {
			if strings.HasPrefix(env, "FIXR_") {
				fmt.Fprintf(os.Stderr, "  - %s\n", env)
			}
		}
	}
}

func LoadSharedConfig() (*SharedConfig, error) {
	config := &SharedConfig{
		Base: Base{
			Env:         os.Getenv("FIXR_BASE_ENV"),
			ServiceName: os.Getenv("FIXR_BASE_SERVICE_NAME"),
			LogLevel:    os.Getenv("FIXR_BASE_LOG_LEVEL"),
		},
	}

	if err := ValidateConfig(config); err != nil {
		return nil, err
	}

	return config, nil
}

func UnmarshalInto(config interface{}) error {
	return ValidateConfig(config)
}

func ValidateConfig(config interface{}) error {
	validate := validator.New()
	return validate.Struct(config)
}
