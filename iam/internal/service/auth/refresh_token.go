package auth

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"go.uber.org/zap"
)

// RefreshToken метод для обновления пары токенов
func (s *service) RefreshToken(ctx context.Context, refreshToken string) (*model.TokenPair, error) {
	tokenClaims, err := s.tokenManager.ValidateRefresh(refreshToken)
	if err != nil {
		if !errors.Is(err, model.ErrInvalidRefreshToken) {
			logger.Error(ctx, "Произошла ошибка при проверке токена",
				zap.Error(err))
		}
		return nil, err
	}
	user, err := s.userRepository.GetUserByUUID(ctx, tokenClaims.UserID.String())
	if err != nil {
		if !errors.Is(err, model.ErrUserNotFound) {
			logger.Error(ctx, "Произошла ошибка при поиске пользователя",
				zap.String("user_id", tokenClaims.UserID.String()),
				zap.Error(err))
		}
		return nil, err
	}
	tokenPair, err := s.tokenManager.Generate(user)
	if err != nil {
		logger.Error(ctx, "Произошла ошибка при генерации токенов",
			zap.String("user_id", tokenClaims.UserID.String()),
			zap.Error(err))
		return nil, err
	}
	return tokenPair, nil
}
