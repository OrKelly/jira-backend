package metrics

import (
	"context"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// HTTPMetrics содержит метрики для HTTP сервера
type HTTPMetrics struct {
	requestsTotal   metric.Int64Counter
	requestDuration metric.Float64Histogram
	requestErrors   metric.Int64Counter
}

// NewHTTPMetrics создает новый экземпляр метрик для HTTP сервера
func NewHTTPMetrics() (*HTTPMetrics, error) {
	meter := otel.Meter("http-server")

	requestsTotal, err := meter.Int64Counter(
		"http_server_request_count",
		metric.WithDescription("Общее количество HTTP запросов"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}

	requestDuration, err := meter.Float64Histogram(
		"http_server_request_duration_seconds",
		metric.WithDescription("Время выполнения HTTP запросов"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10),
	)
	if err != nil {
		return nil, err
	}

	requestErrors, err := meter.Int64Counter(
		"http_server_errors_count",
		metric.WithDescription("Количество ошибок HTTP запросов"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}

	return &HTTPMetrics{
		requestsTotal:   requestsTotal,
		requestDuration: requestDuration,
		requestErrors:   requestErrors,
	}, nil
}

// RecordRequest записывает метрику HTTP запроса
func (m *HTTPMetrics) RecordRequest(ctx context.Context, route, serviceName, method string, statusCode int, duration float64) {
	attrs := []attribute.KeyValue{
		attribute.String("service_name", serviceName),
		attribute.String("http_route", route),
		attribute.String("http_method", method),
		attribute.Int("http_status_code", statusCode),
	}

	m.requestsTotal.Add(ctx, 1, metric.WithAttributes(attrs...))
	m.requestDuration.Record(ctx, duration, metric.WithAttributes(attrs...))

	if statusCode >= 400 {
		errorAttrs := append(attrs, attribute.String("error_type", getHTTPErrorType(statusCode)))
		m.requestErrors.Add(ctx, 1, metric.WithAttributes(errorAttrs...))
	}
}

func getHTTPErrorType(statusCode int) string {
	switch {
	case statusCode >= 500:
		return "server_error"
	case statusCode >= 400:
		return "client_error"
	default:
		return "ok"
	}
}
