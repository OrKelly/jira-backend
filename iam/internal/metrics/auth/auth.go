package auth

import (
	"context"
	"github.com/OrKelly/jira-backend/iam/internal/config"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Metrics метрики сервиса аутентификации
type Metrics struct {
	registerRequests metric.Int64Counter
	registerFailures metric.Int64Counter
	loginRequests    metric.Int64Counter
	loginFailures    metric.Int64Counter
}

func NewMetrics() (*Metrics, error) {
	meter := otel.Meter(config.AppConfig().Service.ServiceName())
	registerRequests, err := meter.Int64Counter(
		"register_requests_total",
		metric.WithDescription("Общее количество запросов на регистрацию"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}
	registerFailures, err := meter.Int64Counter(
		"register_failures_total",
		metric.WithDescription("Количество неудачных регистраций (email уже занят)"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}
	loginRequests, err := meter.Int64Counter(
		"login_requests_total",
		metric.WithDescription("Общее количество запросов на логин"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}
	loginFailures, err := meter.Int64Counter(
		"login_failures_total",
		metric.WithDescription("Количество неудачных попыток входа"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}
	return &Metrics{
		registerRequests: registerRequests,
		registerFailures: registerFailures,
		loginRequests:    loginRequests,
		loginFailures:    loginFailures,
	}, nil
}

// RecordRegisterRequest записывает метрику попытки регистрации
func (m *Metrics) RecordRegisterRequest(ctx context.Context) {
	m.registerRequests.Add(ctx, 1)
}

// RecordRegisterFailure записывает метрику неудачной попытки регистрации
func (m *Metrics) RecordRegisterFailure(ctx context.Context, reason string) {
	m.registerFailures.Add(ctx, 1, metric.WithAttributes(attribute.String("reason", reason)))
}

// RecordLoginRequest записывает метрику попытки аутентификации
func (m *Metrics) RecordLoginRequest(ctx context.Context) {
	m.loginRequests.Add(ctx, 1)
}

// RecordLoginFailure записывает метрику неудачной попытки аутентификации
func (m *Metrics) RecordLoginFailure(ctx context.Context, reason string) {
	m.loginFailures.Add(ctx, 1, metric.WithAttributes(attribute.String("reason", reason)))
}
