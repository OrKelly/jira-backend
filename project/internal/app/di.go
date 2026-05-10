package app

import (
	"context"
	"fmt"
	"github.com/OrKelly/jira-backend/platform/pkg/closer"
	httpmetrics "github.com/OrKelly/jira-backend/platform/pkg/http/metrics"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	httpMiddleware "github.com/OrKelly/jira-backend/platform/pkg/middleware/http"
	projectHTTPAPI "github.com/OrKelly/jira-backend/project/internal/api/http/project/v1"
	"github.com/OrKelly/jira-backend/project/internal/config"
	"github.com/OrKelly/jira-backend/project/internal/repository"
	projectRepository "github.com/OrKelly/jira-backend/project/internal/repository/project/postgres"
	"github.com/OrKelly/jira-backend/project/internal/service"
	projectService "github.com/OrKelly/jira-backend/project/internal/service/project"
	projectSpec "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"github.com/jackc/pgx/v5/pgxpool"
)

type diContainer struct {
	projectHTTPHandler projectSpec.Handler

	projectService service.ProjectService

	projectRepository repository.ProjectRepository

	httpServerMetricsMiddleware *httpMiddleware.HTTPMetricsMiddleware

	dbPool *pgxpool.Pool
}

func NewDiContainer() *diContainer {
	return &diContainer{}
}

func (d *diContainer) ProjectV1HTTPApi(ctx context.Context) projectSpec.Handler {
	if d.projectHTTPHandler == nil {
		logger.Info(ctx, "🔧 ProjectV1HTTPAPI: создаем новый API")
		d.projectHTTPHandler = projectHTTPAPI.NewApi(d.ProjectService(ctx))
		logger.Info(ctx, "✅ ProjectV1HTTPAPI: API создан")
	}
	return d.projectHTTPHandler
}

func (d *diContainer) ProjectService(ctx context.Context) service.ProjectService {
	if d.projectService == nil {
		d.projectService = projectService.NewService(d.ProjectRepository(ctx))
	}
	return d.projectService
}

func (d *diContainer) ProjectRepository(ctx context.Context) repository.ProjectRepository {
	if d.projectRepository == nil {
		d.projectRepository = projectRepository.NewRepository(d.DbPool(ctx))
	}
	return d.projectRepository
}

func (d *diContainer) DbPool(ctx context.Context) *pgxpool.Pool {
	if d.dbPool == nil {
		pool, err := pgxpool.New(ctx, config.AppConfig().DB.URI())
		if err != nil {
			panic(fmt.Sprintf("failed to connect to database: %v", err))
		}

		closer.AddNamed("DB pool", func(ctx context.Context) error {
			d.dbPool.Close()
			return nil
		})
		d.dbPool = pool
	}
	return d.dbPool
}

func (d *diContainer) HTTPServerMetricsMiddleware() *httpMiddleware.HTTPMetricsMiddleware {
	if d.httpServerMetricsMiddleware == nil {
		m, err := httpmetrics.NewHTTPMetrics()
		if err != nil {
			panic(fmt.Sprintf("Failed to initialize http server metrics: %w", err.Error()))
		}
		d.httpServerMetricsMiddleware = httpMiddleware.NewHTTPMetricsMiddleware(
			m,
			config.AppConfig().Service.ServiceName(),
		)
	}
	return d.httpServerMetricsMiddleware
}
