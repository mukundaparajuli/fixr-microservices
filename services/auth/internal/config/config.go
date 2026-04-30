package config

import (
	"time"

	sharedconfig "github.com/mukundaparajuli/fixr/shared/config"
)

type AuthConfig struct {
	Shared       *sharedconfig.SharedConfig `koanf:"-" validate:"required"`
	ServerConfig ServerConfig               `koanf:"server"`
	JWT          JWTConfig                  `koanf:"jwt"`
}

type JWTConfig struct {
	SigningKey string `koanf:"signing_key" validate:"required"`
	ExpiresIn  int    `koanf:"expires_in" validate:"min=1"`
}

type ServerConfig struct {
	Port            int           `koanf:"port" validate:"min=1,max=65535"`
	Host            string        `koanf:"host"`
	ReadTimeout     time.Duration `koanf:"read_timeout"`
	WriteTimeout    time.Duration `koanf:"write_timeout"`
	ShutdownTimeout time.Duration `koanf:"shutdown_timeout"`
}

type DatabaseConfig struct {
	Host     string `koanf:"host" validate:"required"`
	Port     int    `koanf:"port" validate:"min=1,max=65535"`
	User     string `koanf:"user" validate:"required"`
	Password string `koanf:"password" validate:"required"`
	Name     string `koanf:"name" validate:"required"`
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

func LoadConfig() (*AuthConfig, error) {
	sharedCfg, err := sharedconfig.LoadSharedConfig()
	if err != nil {
		return nil, err
	}

	// Set service name if not already set via env var
	sharedCfg.SetServiceName("api-gateway")

	apiCfg := &AuthConfig{
		Shared: sharedCfg,
	}

	// Set defaults before unmarshalling to avoid validation errors on zero values
	apiCfg.ServerConfig.SetDefaults()

	if err := sharedconfig.UnmarshalInto(apiCfg); err != nil {
		return nil, err
	}

	// Apply defaults again in case values weren't overridden from env
	apiCfg.ServerConfig.SetDefaults()

	return apiCfg, nil
}
