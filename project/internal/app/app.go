package app

import (
	"context"
	"fmt"
	"github.com/OrKelly/jira-backend/platform/pkg/closer"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"github.com/OrKelly/jira-backend/platform/pkg/metrics"
	migrator "github.com/OrKelly/jira-backend/platform/pkg/migrator/postgres"
	"github.com/OrKelly/jira-backend/project/internal/config"
	projectSpec "github.com/OrKelly/jira-backend/shared/pkg/openapi/project/v1"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-faster/errors"
	"github.com/jackc/pgx/v5/stdlib"
	"net"
	"net/http"
	"time"
)

// App представляет собой структуру со всеми зависимостями, необходимыми для работы сервиса
type App struct {
	diContainer *diContainer
	listener    net.Listener
	httpServer  *http.Server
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
	return a.runHTTPServer(ctx)
}

func (a *App) initDeps(ctx context.Context) error {
	inits := []func(context.Context) error{
		a.initLogger,
		a.initDI,
		a.initCloser,
		a.initMetrics,
		a.initMigrations,
		a.initHTTPServer,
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

func (a *App) initMetrics(ctx context.Context) error {
	return metrics.InitProvider(ctx, config.AppConfig().Metrics)
}

func (a *App) initCloser(_ context.Context) error {
	closer.SetLogger(logger.Logger())
	return nil
}

func (a *App) initMigrations(ctx context.Context) error {
	pgMigrator := migrator.NewMigrator(stdlib.OpenDBFromPool(a.diContainer.DbPool(ctx)), config.AppConfig().DB.MigrationsDir())
	logger.Info(ctx, "🔧 initMigrations: накатываем миграции")
	err := pgMigrator.Up()
	if err != nil {
		logger.Error(ctx, fmt.Sprintf("❌ initMigrations: ошибка при миграции - %s", err.Error()))
		return fmt.Errorf("failed to migrate DB: %w", err)
	}
	return nil
}

func (a *App) initHTTPServer(ctx context.Context) error {
	projectServer, err := projectSpec.NewServer(a.diContainer.ProjectV1HTTPApi(ctx))
	if err != nil {
		return fmt.Errorf("failed to create auth HTTP server: %w", err)
	}
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(10 * time.Second))
	r.Use(a.diContainer.HTTPServerMetricsMiddleware().Middleware)

	r.Mount("/", projectServer)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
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

func (a *App) runHTTPServer(ctx context.Context) error {
	logger.Info(ctx, fmt.Sprintf("🚀 HTTP Project service server listening on %s",
		config.AppConfig().HTTPServer.Address()))

	err := a.httpServer.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
