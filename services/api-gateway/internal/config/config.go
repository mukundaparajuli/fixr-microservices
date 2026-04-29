package config

import (
	"time"

	sharedconfig "github.com/mukundaparajuli/fixr/shared/config"
)

type APIGatewayConfig struct {
	Shared *sharedconfig.SharedConfig `koanf:"-" validate:"required"`
	Server ServerConfig               `koanf:"server"`
}

type ServerConfig struct {
	Port            int           `koanf:"port" validate:"min=1,max=65535"`
	Host            string        `koanf:"host"`
	ReadTimeout     time.Duration `koanf:"read_timeout"`
	WriteTimeout    time.Duration `koanf:"write_timeout"`
	ShutdownTimeout time.Duration `koanf:"shutdown_timeout"`
}

func (s *ServerConfig) SetDefaults() {
	if s.Port == 0 {
		s.Port = 8080
	}
	if s.Host == "" {
		s.Host = "0.0.0.0"
	}
	if s.ReadTimeout == 0 {
		s.ReadTimeout = 15 * time.Second
	}
	if s.WriteTimeout == 0 {
		s.WriteTimeout = 15 * time.Second
	}
	if s.ShutdownTimeout == 0 {
		s.ShutdownTimeout = 30 * time.Second
	}
}

func LoadConfig() (*APIGatewayConfig, error) {
	sharedCfg, err := sharedconfig.LoadSharedConfig()
	if err != nil {
		return nil, err
	}

	// Set service name if not already set via env var
	sharedCfg.SetServiceName("api-gateway")

	apiCfg := &APIGatewayConfig{
		Shared: sharedCfg,
	}

	// Set defaults before unmarshalling to avoid validation errors on zero values
	apiCfg.Server.SetDefaults()

	if err := sharedconfig.UnmarshalInto(apiCfg); err != nil {
		return nil, err
	}

	// Apply defaults again in case values weren't overridden from env
	apiCfg.Server.SetDefaults()

	return apiCfg, nil
}
