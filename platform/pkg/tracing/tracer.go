package tracing

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.30.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	// DefaultCompressor - алгоритм сжатия по умолчанию
	DefaultCompressor = "gzip"
	// DefaultRetryEnabled - включение повторных попыток по умолчанию
	DefaultRetryEnabled = true
	// DefaultRetryInitialInterval - начальный интервал между повторными попытками
	DefaultRetryInitialInterval = 500 * time.Millisecond
	// DefaultRetryMaxInterval - максимальный интервал между повторными попытками
	DefaultRetryMaxInterval = 5 * time.Second
	// DefaultRetryMaxElapsedTime - максимальное время на все повторные попытки
	DefaultRetryMaxElapsedTime = 30 * time.Second
	// DefaultTimeout - таймаут по умолчанию для операций
	DefaultTimeout = 5 * time.Second
)

// serviceName - имя сервиса для трассировки
var serviceName string

type Config interface {
	CollectorEndpoint() string
	ServiceName() string
	Environment() string
	ServiceVersion() string
}

// InitTracer инициализирует глобальный трейсер OpenTelemetry.
// Функция возвращает ошибку в случае неудачи инициализации.
func InitTracer(ctx context.Context, cfg Config) error {
	serviceName = cfg.ServiceName()

	exporter, err := otlptracegrpc.New(
		ctx,
		otlptracegrpc.WithEndpoint(cfg.CollectorEndpoint()),
		otlptracegrpc.WithInsecure(),
		otlptracegrpc.WithTimeout(DefaultTimeout),
		otlptracegrpc.WithCompressor(DefaultCompressor),
		otlptracegrpc.WithRetry(otlptracegrpc.RetryConfig{
			Enabled:         DefaultRetryEnabled,
			InitialInterval: DefaultRetryInitialInterval,
			MaxInterval:     DefaultRetryMaxInterval,
			MaxElapsedTime:  DefaultRetryMaxElapsedTime,
		}),
	)
	if err != nil {
		return err
	}

	attributeResource, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName()),
			semconv.ServiceVersion(cfg.ServiceVersion()),
			attribute.String("environment", cfg.Environment()),
		),
		resource.WithHost(),
		resource.WithOS(),
		resource.WithProcess(),
		resource.WithContainer(),
		resource.WithTelemetrySDK(),
	)
	if err != nil {
		return err
	}

	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(attributeResource),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(getSamplingRatio(cfg.Environment())))),
	)

	otel.SetTracerProvider(tracerProvider)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return nil
}

// ShutdownTracer закрывает глобальный трейсер OpenTelemetry.
func ShutdownTracer(ctx context.Context) error {
	provider := otel.GetTracerProvider()
	if provider == nil {
		return nil
	}

	tracerProvider, ok := provider.(*sdktrace.TracerProvider)
	if !ok {
		return nil
	}

	err := tracerProvider.Shutdown(ctx)
	if err != nil {
		// Ошибки при закрытии не критичны, но могут привести к потере последних трейсов
		return err
	}

	return nil
}

// StartSpan создает новый спан и возвращает его вместе с новым контекстом.
func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return otel.Tracer(serviceName).Start(ctx, name, opts...)
}

// SpanFromContext возвращает текущий активный спан из контекста.
func SpanFromContext(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}

// TraceIDFromContext извлекает trace ID из контекста.
func TraceIDFromContext(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if !span.SpanContext().IsValid() {
		return ""
	}

	return span.SpanContext().TraceID().String()
}

// EndSpanWithStatus завершает спан с установкой статуса в зависимости от ошибки.
func EndSpanWithStatus(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	} else {
		span.SetStatus(codes.Ok, "success")
	}
	span.End()
}

// RecoverSpan восстанавливает после panic и корректно завершает спан.
func RecoverSpan(span trace.Span) {
	if r := recover(); r != nil {
		err, ok := r.(error)
		if !ok {
			err = fmt.Errorf("panic: %v", r)
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.End()
		panic(r) // Re-panic после записи в спан
	}
}

// getSamplingRatio возвращает коэффициент семплирования в зависимости от окружения.
func getSamplingRatio(environment string) float64 {
	switch environment {
	case "production", "prod":
		// В продакшене сохраняем 10% трейсов для снижения нагрузки
		return 0.1
	case "staging", "stage":
		// В staging сохраняем 50% трейсов для баланса между детализацией и производительностью
		return 0.5
	case "development", "dev", "local":
		// В разработке сохраняем 100% трейсов для полной детализации
		return 1.0
	default:
		// По умолчанию используем консервативный подход
		return 0.1
	}
}
