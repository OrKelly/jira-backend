package metrics

import (
	"context"
)

// AuthMetrics метрики для работы с аутентификацией пользователей
type AuthMetrics interface {
	RecordRegisterRequest(ctx context.Context)
	RecordRegisterFailure(ctx context.Context, reason string)

	RecordLoginRequest(ctx context.Context)
	RecordLoginFailure(ctx context.Context, reason string)
}
