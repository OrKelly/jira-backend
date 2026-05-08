package config

import (
	"github.com/OrKelly/jira-backend/iam/internal/config/env"
	"github.com/joho/godotenv"
	"os"
)

var appConfig *config

type config struct {
	Service    ServiceConfig
	Logger     LoggerConfig
	HTTPServer HTTPServerConfig
	GRPCServer GRPCServerConfig
	DB         DBConfig
	JWT        JWTConfig
	Metrics    MetricsConfig
}

// Load создает и заполняет конфигурацию сервиса
func Load(path ...string) error {
	err := godotenv.Load(path...)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	serviceCfg, err := env.NewServiceConfig()
	if err != nil {
		return err
	}
	loggerCfg, err := env.NewLoggerConfig()
	if err != nil {
		return err
	}
	httpServerCfg, err := env.NewHttpServerConfig()
	if err != nil {
		return err
	}
	grpcServerCfg, err := env.NewGRPCServerConfig()
	if err != nil {
		return err
	}
	dbCfg, err := env.NewPostgresConfig()
	if err != nil {
		return err
	}
	jwtCfg, err := env.NewJWTConfig()
	if err != nil {
		return err
	}
	metricsCfg, err := env.NewMetricsConfig()
	if err != nil {
		return err
	}
	appConfig = &config{
		Service:    serviceCfg,
		Logger:     loggerCfg,
		HTTPServer: httpServerCfg,
		GRPCServer: grpcServerCfg,
		DB:         dbCfg,
		JWT:        jwtCfg,
		Metrics:    metricsCfg,
	}
	return nil
}

// AppConfig геттер для получения конфигурации
func AppConfig() *config {
	return appConfig
}
