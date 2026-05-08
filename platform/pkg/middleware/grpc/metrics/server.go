package metrics

import (
	"context"
	grpcmetrics "github.com/OrKelly/jira-backend/platform/pkg/grpc/metrics"
	"google.golang.org/grpc"
	"time"
)

type ServerMetricsInterceptor struct {
	metrics    *grpcmetrics.ServerMetrics
	serverName string
}

func NewServerMetricsInterceptor(metrics *grpcmetrics.ServerMetrics, serverName string) *ServerMetricsInterceptor {
	return &ServerMetricsInterceptor{metrics: metrics, serverName: serverName}
}

// UnaryServerInterceptor MetricsInterceptor создает unary client interceptor для мониторинга gRPC запросов
func (s *ServerMetricsInterceptor) UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		resp, err := handler(ctx, req)

		duration := time.Since(start).Seconds()
		method := info.FullMethod
		serviceName := extractServiceName(method)

		s.metrics.RecordRequest(ctx, method, serviceName, s.serverName, duration, err)

		return resp, err
	}
}
