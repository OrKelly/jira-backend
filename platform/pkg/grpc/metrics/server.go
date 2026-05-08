package metrics

import (
	"context"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ServerMetrics содержит метрики для gRPC сервера
type ServerMetrics struct {
	requestsTotal   metric.Int64Counter
	requestDuration metric.Float64Histogram
	requestErrors   metric.Int64Counter
}

// NewServerMetrics создает новый экземпляр метрик для gRPC сервера
func NewServerMetrics() (*ServerMetrics, error) {
	meter := otel.Meter("grpc-server")

	requestsTotal, err := meter.Int64Counter(
		"grpc_server_requests_total",
		metric.WithDescription("Общее количество gRPC серверных запросов"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}

	requestDuration, err := meter.Float64Histogram(
		"grpc_server_request_duration_seconds",
		metric.WithDescription("Время выполнения gRPC серверных запросов"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10),
	)
	if err != nil {
		return nil, err
	}

	requestErrors, err := meter.Int64Counter(
		"grpc_server_errors_total",
		metric.WithDescription("Количество ошибок gRPC серверных запросов"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}

	return &ServerMetrics{
		requestsTotal:   requestsTotal,
		requestDuration: requestDuration,
		requestErrors:   requestErrors,
	}, nil
}

func (m *ServerMetrics) RecordRequest(
	ctx context.Context,
	method string,
	serviceName string,
	serverName string,
	duration float64,
	err error,
) {
	statusCode := codes.OK
	if err != nil {
		if st, ok := status.FromError(err); ok {
			statusCode = st.Code()
		} else {
			statusCode = codes.Unknown
		}
	}

	attrs := []attribute.KeyValue{
		attribute.String("service", serviceName),
		attribute.String("grpc_service", serverName),
		attribute.String("method", method),
		attribute.String("status_code", statusCode.String()),
	}

	m.requestsTotal.Add(ctx, 1, metric.WithAttributes(attrs...))
	m.requestDuration.Record(ctx, duration, metric.WithAttributes(attrs...))

	if err != nil {
		errorAttrs := append(attrs, attribute.String("error_type", getErrorType(statusCode)))
		m.requestErrors.Add(ctx, 1, metric.WithAttributes(errorAttrs...))
	}
}
