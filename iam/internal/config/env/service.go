package env

import (
	"github.com/caarlos0/env/v11"
)

type serviceEnvConfig struct {
	ServiceName string `env:"SERVICE_NAME,required"`
	Environment string `env:"ENVIRONMENT" envDefault:"development"`
}

type serviceConfig struct {
	raw serviceEnvConfig
}

// NewServiceConfig создает конфигурацию сервиса
func NewServiceConfig() (*serviceConfig, error) {
	var raw serviceEnvConfig
	if err := env.Parse(&raw); err != nil {
		return nil, err
	}
	return &serviceConfig{raw: raw}, nil
}

func (cfg *serviceConfig) ServiceName() string {
	return cfg.raw.ServiceName
}

func (cfg *serviceConfig) Environment() string {
	return cfg.raw.Environment
}
