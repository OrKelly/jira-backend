package v1

import (
	"context"
	"fmt"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	authv3 "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	typev3 "github.com/envoyproxy/go-control-plane/envoy/type/v3"
	"go.uber.org/zap"
	statusv3 "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"net/http"
	"strings"
	"time"
)

const (
	HeaderContentType = "content-type"
	HeaderAuthStatus  = "x-auth-status"

	HeaderAuthorization = "authorization"

	ContentTypeJSON = "application/json"

	AuthStatusDenied = "denied"
)

func (a *api) Check(ctx context.Context, req *authv3.CheckRequest) (*authv3.CheckResponse, error) {
	logger.Info(ctx, "🔒 Вызвана внутренняя аутентификация")
	accessToken, err := a.extractAccessToken(ctx, req)
	if err != nil {
		logger.Error(ctx, "❌ Ошибка при попытке изьятия токена", zap.Error(err))
		return a.denyRequest("Missing or invalid token", http.StatusUnauthorized), nil
	}
	user, err := a.service.ValidateToken(ctx, accessToken)
	if err != nil {
		return a.denyRequest("Invalid token", http.StatusUnauthorized), err
	}

	logger.Info(ctx, "✅ Пользователь успешно аутентифицирован", zap.String("id", user.ID.String()))
	return a.allowRequest(user), nil

}

func (a *api) extractAccessToken(ctx context.Context, req *authv3.CheckRequest) (string, error) {
	if req.Attributes == nil || req.Attributes.Request == nil {
		return "", fmt.Errorf("HTTP Request missing attributes")
	}

	headers := req.Attributes.Request.Http.Headers
	authHeader := headers[HeaderAuthorization]

	if authHeader == "" {
		logger.Error(ctx, "❌ Authorization header not found")
		return "", fmt.Errorf("authorization header not found")
	}

	// Удаляем Bearer префикс
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		logger.Error(ctx, "❌ Invalid authorization header format")
		return "", fmt.Errorf("invalid authorization header format")
	}

	logger.Info(ctx, "✅ Access token extracted")
	return parts[1], nil
}

func (a *api) allowRequest(user *model.User) *authv3.CheckResponse {
	headers := []*corev3.HeaderValueOption{
		{
			Header: &corev3.HeaderValue{
				Key:   "x-user-id",
				Value: user.ID.String(),
			},
		},
	}

	return &authv3.CheckResponse{
		Status: &statusv3.Status{Code: int32(codes.OK)},
		HttpResponse: &authv3.CheckResponse_OkResponse{
			OkResponse: &authv3.OkHttpResponse{
				Headers:         headers,
				HeadersToRemove: []string{HeaderAuthorization},
			},
		},
	}
}

func (a *api) denyRequest(message string, statusCode int32) *authv3.CheckResponse {
	return &authv3.CheckResponse{
		Status: &statusv3.Status{Code: int32(codes.Unauthenticated)},
		HttpResponse: &authv3.CheckResponse_DeniedResponse{
			DeniedResponse: &authv3.DeniedHttpResponse{
				Status: &typev3.HttpStatus{
					Code: typev3.StatusCode(statusCode),
				},
				Body: fmt.Sprintf(`{"error": "%s", "timestamp": "%s"}`,
					message, time.Now().Format(time.RFC3339)),
				Headers: []*corev3.HeaderValueOption{
					{
						Header: &corev3.HeaderValue{
							Key:   HeaderContentType,
							Value: ContentTypeJSON,
						},
					},
					{
						Header: &corev3.HeaderValue{
							Key:   HeaderAuthStatus,
							Value: AuthStatusDenied,
						},
					},
				},
			},
		},
	}
}
