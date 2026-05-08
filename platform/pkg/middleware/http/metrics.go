package middleware

import (
	"net/http"
	"time"

	httpmetrics "github.com/OrKelly/jira-backend/platform/pkg/http/metrics"
)

type HTTPMetricsMiddleware struct {
	metrics     *httpmetrics.HTTPMetrics
	serviceName string
}

// NewHTTPMetricsMiddleware создает новый HTTP middleware для сбора метрик
func NewHTTPMetricsMiddleware(metrics *httpmetrics.HTTPMetrics, serviceName string) *HTTPMetricsMiddleware {
	return &HTTPMetricsMiddleware{
		metrics:     metrics,
		serviceName: serviceName,
	}
}

// Middleware возвращает HTTP middleware для сбора метрик
func (m *HTTPMetricsMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		duration := time.Since(start).Seconds()
		route := r.URL.Path
		method := r.Method
		statusCode := rw.statusCode

		m.metrics.RecordRequest(r.Context(), route, m.serviceName, method, statusCode, duration)
	})
}

// responseWriter обертка для захвата HTTP статуса
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
