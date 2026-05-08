package app

import (
	"context"
	"fmt"
	authGRPCAPI "github.com/OrKelly/jira-backend/iam/internal/api/grpc/auth/v1"
	userGRPCAPI "github.com/OrKelly/jira-backend/iam/internal/api/grpc/user/v1"
	authHTTPAPI "github.com/OrKelly/jira-backend/iam/internal/api/http/auth/v1"
	"github.com/OrKelly/jira-backend/iam/internal/config"
	"github.com/OrKelly/jira-backend/iam/internal/metrics"
	authMetrics "github.com/OrKelly/jira-backend/iam/internal/metrics/auth"
	"github.com/OrKelly/jira-backend/iam/internal/password"
	hasher "github.com/OrKelly/jira-backend/iam/internal/password/argon2"
	"github.com/OrKelly/jira-backend/iam/internal/repository"
	userRepo "github.com/OrKelly/jira-backend/iam/internal/repository/user/postgres"
	"github.com/OrKelly/jira-backend/iam/internal/service"
	authService "github.com/OrKelly/jira-backend/iam/internal/service/auth"
	userService "github.com/OrKelly/jira-backend/iam/internal/service/user"
	"github.com/OrKelly/jira-backend/iam/internal/token"
	tokenManager "github.com/OrKelly/jira-backend/iam/internal/token/jwt"
	"github.com/OrKelly/jira-backend/platform/pkg/closer"
	grpcMetrics "github.com/OrKelly/jira-backend/platform/pkg/grpc/metrics"
	httpmetrics "github.com/OrKelly/jira-backend/platform/pkg/http/metrics"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	grpcMetricsMiddleware "github.com/OrKelly/jira-backend/platform/pkg/middleware/grpc/metrics"
	httpMiddleware "github.com/OrKelly/jira-backend/platform/pkg/middleware/http"
	authSpec "github.com/OrKelly/jira-backend/shared/pkg/openapi/iam/v1"
	authPb "github.com/OrKelly/jira-backend/shared/pkg/proto/auth/v1"
	userPb "github.com/OrKelly/jira-backend/shared/pkg/proto/user/v1"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type diContainer struct {
	authHTTPHandler authSpec.Handler
	authGRPCHandler authPb.AuthServiceServer
	userGRPCHandler userPb.UserServiceServer

	authService service.AuthService
	userService service.UserService

	userRepo repository.UserRepository

	tokenManager token.Manager
	hasher       password.Hasher
	metrics      metrics.AuthMetrics

	grpcServerMetricsInterceptor grpc.UnaryServerInterceptor
	httpServerMetricsMiddleware  *httpMiddleware.HTTPMetricsMiddleware

	dbPool *pgxpool.Pool
}

// NewDiContainer инициализирует di контейнер
func NewDiContainer() *diContainer {
	return &diContainer{}
}

func (d *diContainer) AuthV1HTTPApi(ctx context.Context) authSpec.Handler {
	if d.authHTTPHandler == nil {
		logger.Info(ctx, "🔧 AuthV1HTTPAPI: создаем новый API")
		d.authHTTPHandler = authHTTPAPI.NewApi(d.AuthService(ctx))
		logger.Info(ctx, "✅ AuthV1HTTPAPI: API создан")
	}
	return d.authHTTPHandler
}

func (d *diContainer) AuthV1GRPCApi(ctx context.Context) authPb.AuthServiceServer {
	if d.authGRPCHandler == nil {
		logger.Info(ctx, "🔧 AuthV1GRPCAPI: создаем новый API")
		d.authGRPCHandler = authGRPCAPI.NewApi(d.AuthService(ctx))
		logger.Info(ctx, "✅ AuthV1GRPCAPI: API создан")
	}
	return d.authGRPCHandler
}

func (d *diContainer) UserV1GRPCApi(ctx context.Context) userPb.UserServiceServer {
	if d.userGRPCHandler == nil {
		logger.Info(ctx, "🔧 UserV1GRPCAPI: создаем новый API")
		d.userGRPCHandler = userGRPCAPI.NewApi(d.UserService(ctx))
		logger.Info(ctx, "✅ UserV1GRPCAPI: API создан")
	}
	return d.userGRPCHandler
}

func (d *diContainer) AuthService(ctx context.Context) service.AuthService {
	if d.authService == nil {
		d.authService = authService.NewService(d.UserRepository(ctx), d.TokenManager(), d.Hasher(), d.Metrics())
	}
	return d.authService
}

func (d *diContainer) UserService(ctx context.Context) service.UserService {
	if d.userService == nil {
		d.userService = userService.NewService(d.UserRepository(ctx))
	}
	return d.userService
}

func (d *diContainer) UserRepository(ctx context.Context) repository.UserRepository {
	if d.userRepo == nil {
		d.userRepo = userRepo.NewRepository(d.DBPool(ctx))
	}
	return d.userRepo
}

func (d *diContainer) TokenManager() token.Manager {
	if d.tokenManager == nil {
		d.tokenManager = tokenManager.NewManager(config.AppConfig().JWT)
	}
	return d.tokenManager
}

func (d *diContainer) Hasher() password.Hasher {
	if d.hasher == nil {
		d.hasher = hasher.NewArgon2Hasher()
	}
	return d.hasher
}

func (d *diContainer) Metrics() metrics.AuthMetrics {
	if d.metrics == nil {
		m, err := authMetrics.NewMetrics()
		if err != nil {
			panic(fmt.Sprintf("Failed to initialize auth metrics: %w", err.Error()))
		}
		d.metrics = m
	}
	return d.metrics
}

func (d *diContainer) DBPool(ctx context.Context) *pgxpool.Pool {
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

func (d *diContainer) GRPCServerMetricsInterceptor() grpc.UnaryServerInterceptor {
	if d.grpcServerMetricsInterceptor == nil {
		m, err := grpcMetrics.NewServerMetrics()
		if err != nil {
			panic(fmt.Sprintf("Failed to initialize grpc server metrics: %w", err.Error()))
		}
		d.grpcServerMetricsInterceptor = grpcMetricsMiddleware.NewServerMetricsInterceptor(
			m,
			config.AppConfig().Service.ServiceName(),
		).UnaryServerInterceptor()
	}
	return d.grpcServerMetricsInterceptor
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
