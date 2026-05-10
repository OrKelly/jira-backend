package main

import (
	"context"
	"fmt"
	"github.com/OrKelly/jira-backend/platform/pkg/closer"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"github.com/OrKelly/jira-backend/project/internal/app"
	"github.com/OrKelly/jira-backend/project/internal/config"
	"go.uber.org/zap"
	"os/signal"
	"syscall"
	"time"
)

const configPath = "../deploy/compose/project/.env"

func main() {
	err := config.Load(configPath)
	if err != nil {
		panic(fmt.Errorf("failed to load config: %w", err))
	}
	appCtx, appCancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer appCancel()
	defer gracefulShutdown()
	closer.Configure(syscall.SIGINT, syscall.SIGTERM)
	a, err := app.New(appCtx)
	if err != nil {
		logger.Error(appCtx, "❌ Не удалось создать приложение", zap.Error(err))
		return
	}

	err = a.Run(appCtx)
	if err != nil {
		logger.Error(appCtx, "❌ Ошибка при работе приложения", zap.Error(err))
		return
	}
}

func gracefulShutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := closer.CloseAll(ctx); err != nil {
		logger.Error(ctx, "❌ Ошибка при завершении работы", zap.Error(err))
	}
}
