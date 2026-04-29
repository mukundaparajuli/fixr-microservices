package config

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Base     Base     `koanf:"base" validate:"required"`
	Database Database `koanf:"database" validate:"requried"`
	Redis    Redis    `koanf:"redis" validate:"required"`
	Kafka    Kafka    `koanf:"kafka" validate:"required"`
}

type Base struct {
	Env         string `koanf:"env" validate:"required"`
	ServiceName string `koanf:"service_name" validate:"required"`
	LogLevel    string `koanf:"log_level" validate:"required,oneof=debug info warn error"`
}

type Database struct {
	Host            string `koanf:"host" validate:"required"`
	Port            int    `koanf:"port" validate:"required"`
	User            string `koanf:"user" validate:"required"`
	Password        string `koanf:"password"`
	Name            string `koanf:"name" validate:"required"`
	SSLMode         string `koanf:"ssl_mode" validate:"required"`
	MaxOpenConns    int    `koanf:"max_open_conns" validate:"required"`
	MaxIdleConns    int    `koanf:"max_idle_conns" validate:"required"`
	ConnMaxLifetime int    `koanf:"conn_max_lifetime" validate:"required"`
	ConnMaxIdleTime int    `koanf:"conn_max_idle_time" validate:"required"`
}

type Redis struct {
	Address string `koanf:"address" validate:"required"`
}

type Kafka struct {
	Brokers []string `koanf:"brokers" validate:"required"`
}

func LoadConfig() (*Config, error) {

	var k = koanf.New(".")

	err := k.Load(env.Provider("FIXR", env.Opt{
		Prefix: "FIXR_",
		TransformFunc: func(k, v string) (string, any) {
			k = strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(k, "FIXR")), "_", ".")

			if strings.Contains(v, " ") {
				return k, strings.Split(v, " ")
			}

			return k, v
		},
	}), nil)
	if err != nil {
		//TODO: Setup logger and do what is necessary
	}

	mainConfig := &Config{}
	err = k.UnmarshalWithConf("", mainConfig, koanf.UnmarshalConf{Tag: "koanf"})
	if err != nil {
		//TODO: Setup logger and do what is necessary
	}

	validate := validator.New()
	err = validate.Struct(mainConfig)
	if err != nil {
		//TODO: Setup logger and do what is necessary
	}

	return mainConfig, nil
}
