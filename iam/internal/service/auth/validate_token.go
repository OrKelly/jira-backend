package auth

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"go.uber.org/zap"
)

// ValidateToken метод для валидации токена
func (s *service) ValidateToken(ctx context.Context, token string) (*model.User, error) {
	tokenClaims, err := s.tokenManager.ValidateAccess(token)
	if err != nil {
		if !errors.Is(err, model.ErrInvalidAccessToken) {
			logger.Error(ctx, "Произошла ошибка при проверке токена",
				zap.Error(err))
		}
		return nil, err
	}
	return &model.User{ID: tokenClaims.UserID}, nil
}
