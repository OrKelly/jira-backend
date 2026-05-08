package v1

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	authV1 "github.com/OrKelly/jira-backend/shared/pkg/proto/auth/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// VerifyToken проверяет токен доступа и возвращает айди пользователя
func (a *api) VerifyToken(ctx context.Context, request *authV1.VerifyTokenRequest) (*authV1.VerifyTokenResponse, error) {
	user, err := a.service.ValidateToken(ctx, request.GetAccessToken())
	if err != nil {
		if errors.Is(err, model.ErrInvalidAccessToken) {
			return nil, status.Error(codes.PermissionDenied, "Неверный токен или его срок жизни истек")
		}
		if errors.Is(err, model.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "Пользователь не найден")
		}
		return nil, status.Error(codes.Internal, "Internal Server Error")
	}
	return &authV1.VerifyTokenResponse{UserId: user.ID.String()}, nil
}
