package config

import "time"

type ServiceConfig interface {
	ServiceName() string
	Environment() string
}

type LoggerConfig interface {
	Level() string
	AsJson() bool
	Outputs() string
	OtelEndpoint() string
}

type DBConfig interface {
	URI() string
	MigrationsDir() string
}

type HTTPServerConfig interface {
	Address() string
	ReadTimeout() time.Duration
	WriteTimeout() time.Duration
	ShutdownTimeout() time.Duration
}

type MetricsConfig interface {
	CollectorEndpoint() string
	CollectorInterval() time.Duration
}
