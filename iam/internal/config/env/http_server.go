package env

import (
	"github.com/caarlos0/env/v11"
	"net"
	"time"
)

type httpServerEnvConfig struct {
	Host            string        `env:"HTTP_SERVER_HOST,required"`
	Port            string        `env:"HTTP_SERVER_PORT,required"`
	ReadTimeout     time.Duration `env:"HTTP_SERVER_READ_TIMEOUT,required"`
	WriteTimeout    time.Duration `env:"HTTP_SERVER_WRITE_TIMEOUT,required"`
	ShutdownTimeout time.Duration `env:"HTTP_SERVER_SHUTDOWN_TIMEOUT,required"`
}

type httpServerConfig struct {
	raw httpServerEnvConfig
}

// NewHttpServerConfig создает конфигурацию http сервера
func NewHttpServerConfig() (*httpServerConfig, error) {
	var raw httpServerEnvConfig
	if err := env.Parse(&raw); err != nil {
		return nil, err
	}

	return &httpServerConfig{raw: raw}, nil
}

func (c *httpServerConfig) Address() string {
	return net.JoinHostPort(c.raw.Host, c.raw.Port)
}
func (c *httpServerConfig) ReadTimeout() time.Duration {
	return c.raw.ReadTimeout
}

func (c *httpServerConfig) WriteTimeout() time.Duration {
	return c.raw.WriteTimeout
}

func (c *httpServerConfig) ShutdownTimeout() time.Duration {
	return c.raw.ShutdownTimeout
}
