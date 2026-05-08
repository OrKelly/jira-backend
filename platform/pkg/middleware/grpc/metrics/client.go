package metrics

import (
	"context"
	grpcmetrics "github.com/OrKelly/jira-backend/platform/pkg/grpc/metrics"
	"google.golang.org/grpc"
	"time"
)

type ClientMetricsInterceptor struct {
	metrics *grpcmetrics.ClientMetrics
}

// NewClientMetricsInterceptor создает новый interceptor с метриками
func NewClientMetricsInterceptor(metrics *grpcmetrics.ClientMetrics) *ClientMetricsInterceptor {
	return &ClientMetricsInterceptor{
		metrics: metrics,
	}
}

// UnaryClientInterceptor MetricsInterceptor создает unary client interceptor для мониторинга gRPC запросов
func (c *ClientMetricsInterceptor) UnaryClientInterceptor() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		startTime := time.Now()

		// Выполняем запрос
		err := invoker(ctx, method, req, reply, cc, opts...)

		// Формируем атрибуты
		duration := time.Since(startTime).Seconds()
		serviceName := extractServiceName(method)

		c.metrics.RecordRequest(ctx, method, serviceName, duration, err)

		return err
	}
}
