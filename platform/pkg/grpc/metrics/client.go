package metrics

import (
	"context"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ClientMetrics содержит метрики для gRPC клиентов
type ClientMetrics struct {
	requestsTotal    metric.Int64Counter
	requestDuration  metric.Float64Histogram
	requestErrors    metric.Int64Counter
	connectionStatus metric.Int64UpDownCounter
}

// newClientMetrics создает новый экземпляр метрик для gRPC клиентов
func NewClientMetrics() (*ClientMetrics, error) {
	meter := otel.Meter("grpc-client")

	// Счетчик общего количества запросов
	requestsTotal, err := meter.Int64Counter(
		"grpc_client_requests_total",
		metric.WithDescription("Общее количество gRPC клиентских запросов"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}

	// Гистограмма времени выполнения запросов
	requestDuration, err := meter.Float64Histogram(
		"grpc_client_request_duration_seconds",
		metric.WithDescription("Время выполнения gRPC клиентских запросов"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10),
	)
	if err != nil {
		return nil, err
	}

	// Счетчик ошибок запросов
	requestErrors, err := meter.Int64Counter(
		"grpc_client_request_errors_total",
		metric.WithDescription("Количество ошибок gRPC клиентских запросов"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}

	// Gauge статуса соединений
	connectionStatus, err := meter.Int64UpDownCounter(
		"grpc_client_connection_status",
		metric.WithDescription("Статус соединений с gRPC сервисами"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, err
	}

	return &ClientMetrics{
		requestsTotal:    requestsTotal,
		requestDuration:  requestDuration,
		requestErrors:    requestErrors,
		connectionStatus: connectionStatus,
	}, nil
}

func (m *ClientMetrics) RecordRequest(ctx context.Context, method string, serviceName string, duration float64, err error) {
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

func (m *ClientMetrics) RecordConnectionStatus(ctx context.Context, service string, isConnected bool) {
	attrs := []attribute.KeyValue{
		attribute.String("service", service),
	}

	var status int64
	if isConnected {
		status = 1
	}

	m.connectionStatus.Add(ctx, status, metric.WithAttributes(attrs...))
}
