package app

import (
	"context"
	"fmt"
	"github.com/OrKelly/jira-backend/iam/internal/config"
	"github.com/OrKelly/jira-backend/platform/pkg/closer"
	"github.com/OrKelly/jira-backend/platform/pkg/grpc/health"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"github.com/OrKelly/jira-backend/platform/pkg/metrics"
	migrator "github.com/OrKelly/jira-backend/platform/pkg/migrator/postgres"
	authSpec "github.com/OrKelly/jira-backend/shared/pkg/openapi/iam/v1"
	authPb "github.com/OrKelly/jira-backend/shared/pkg/proto/auth/v1"
	userPb "github.com/OrKelly/jira-backend/shared/pkg/proto/user/v1"
	authv3 "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-faster/errors"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
	"net"
	"net/http"
	"time"
)

// App представляет собой структуру со всеми зависимостями, необходимыми для работы сервиса
type App struct {
	diContainer *diContainer
	listener    net.Listener
	httpServer  *http.Server
	grpcServer  *grpc.Server
}

// New инициализирует сервис
func New(ctx context.Context) (*App, error) {
	a := &App{}
	err := a.initDeps(ctx)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// Run запускает сервис
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 2)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		if err := a.runHTTPServer(ctx); err != nil {
			errCh <- errors.Errorf("grpc server crashed: %v", err)
		}
	}()
	go func() {
		if err := a.runGRPCServer(ctx); err != nil {
			errCh <- errors.Errorf("grpc server crashed: %v", err)
		}
	}()
	select {
	case <-ctx.Done():
		logger.Info(ctx, "Shutdown signal received")
	case err := <-errCh:
		logger.Error(ctx, "Component crashed, shutting down", zap.Error(err))
		cancel()
		<-ctx.Done()
		return err
	}
	return nil
}

func (a *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		a.initLogger,
		a.initDI,
		a.initCloser,
		a.initMigrations,
		a.initListener,
		a.initMetrics,
		a.initHTTPServer,
		a.initGRPCServer,
	}
	for _, f := range inits {
		err := f(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

func (a *App) initDI(ctx context.Context) error {
	a.diContainer = NewDiContainer()
	return nil
}

func (a *App) initLogger(ctx context.Context) error {
	return logger.Init(
		ctx,
		config.AppConfig().Logger.Level(),
		config.AppConfig().Logger.AsJson(),
		config.AppConfig().Logger.Outputs(),
		config.AppConfig().Logger.OtelEndpoint(),
		config.AppConfig().Service.ServiceName(),
		config.AppConfig().Service.Environment(),
	)
}

func (a *App) initCloser(_ context.Context) error {
	closer.SetLogger(logger.Logger())
	return nil
}

func (a *App) initMigrations(ctx context.Context) error {
	pgMigrator := migrator.NewMigrator(stdlib.OpenDBFromPool(a.diContainer.DBPool(ctx)), config.AppConfig().DB.MigrationsDir())
	logger.Info(ctx, "🔧 initMigrations: накатываем миграции")
	err := pgMigrator.Up()
	if err != nil {
		logger.Error(ctx, fmt.Sprintf("❌ initMigrations: ошибка при миграции - %s", err.Error()))
		return fmt.Errorf("failed to migrate DB: %w", err)
	}
	return nil
}

func (a *App) initMetrics(ctx context.Context) error {
	return metrics.InitProvider(ctx, config.AppConfig().Metrics)
}

func (a *App) initListener(_ context.Context) error {
	listener, err := net.Listen("tcp", config.AppConfig().GRPCServer.Address())
	if err != nil {
		return err
	}
	closer.AddNamed("TCP listener", func(ctx context.Context) error {
		lerr := listener.Close()
		if lerr != nil && !errors.Is(lerr, net.ErrClosed) {
			return lerr
		}

		return nil
	})

	a.listener = listener

	return nil
}

func (a *App) initHTTPServer(ctx context.Context) error {
	authServer, err := authSpec.NewServer(a.diContainer.AuthV1HTTPApi(ctx))
	if err != nil {
		return fmt.Errorf("failed to create auth HTTP server: %w", err)
	}
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))
	r.Use(a.diContainer.HTTPServerMetricsMiddleware().Middleware)

	r.Mount("/", authServer)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	r.Get("/protect", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	a.httpServer = &http.Server{
		Addr:         config.AppConfig().HTTPServer.Address(),
		Handler:      r,
		ReadTimeout:  config.AppConfig().HTTPServer.ReadTimeout(),
		WriteTimeout: config.AppConfig().HTTPServer.WriteTimeout(),
	}
	closer.AddNamed("HTTP server", func(ctx context.Context) error {
		shutdownCtx, cancel := context.WithTimeout(ctx, config.AppConfig().HTTPServer.ShutdownTimeout())
		defer cancel()

		err := a.httpServer.Shutdown(shutdownCtx)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	return nil
}

func (a *App) initGRPCServer(ctx context.Context) error {
	a.grpcServer = grpc.NewServer(grpc.Creds(
		insecure.NewCredentials()),
		grpc.ChainUnaryInterceptor(a.diContainer.GRPCServerMetricsInterceptor()),
	)
	closer.AddNamed("gRPC server", func(ctx context.Context) error {
		a.grpcServer.GracefulStop()
		return nil
	})

	if config.AppConfig().Service.Environment() == "development" {
		reflection.Register(a.grpcServer)
	}

	health.RegisterService(a.grpcServer)
	authv3.RegisterAuthorizationServer(a.grpcServer, a.diContainer.AuthV1GRPCApi(ctx))

	authPb.RegisterAuthServiceServer(a.grpcServer, a.diContainer.AuthV1GRPCApi(ctx))
	userPb.RegisterUserServiceServer(a.grpcServer, a.diContainer.UserV1GRPCApi(ctx))

	return nil
}

func (a *App) runHTTPServer(ctx context.Context) error {
	logger.Info(ctx, fmt.Sprintf("🚀 HTTP IAM service server listening on %s",
		config.AppConfig().HTTPServer.Address()))

	err := a.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (a *App) runGRPCServer(ctx context.Context) error {
	logger.Info(ctx, fmt.Sprintf("🚀 gRPC IAM server listening on %s", config.AppConfig().GRPCServer.Address()))

	err := a.grpcServer.Serve(a.listener)
	if err != nil {
		return err
	}

	return nil
}
