package auth

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"go.uber.org/zap"
)

// Login метод аутентификации пользователя
func (s *service) Login(ctx context.Context, loginInfo *model.UserLoginInfo) (*model.TokenPair, error) {
	s.metrics.RecordLoginRequest(ctx)
	user, err := s.userRepository.GetUserByEmail(ctx, loginInfo.Email)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			s.metrics.RecordLoginFailure(ctx, "wrong_credentials")
			return nil, model.ErrInvalidCredentials
		}
		s.metrics.RecordLoginFailure(ctx, "get_user_by_email_failed")
		return nil, err
	}
	verified, err := s.hasher.Verify(loginInfo.Password, user.PasswordHash)
	if err != nil {
		s.metrics.RecordLoginFailure(ctx, "hash_verify_failed")
		logger.Error(ctx, "❌ Ошибка при попытке сравнения хэшей паролей",
			zap.String("email", loginInfo.Email),
			zap.Error(err),
		)
		return nil, err
	}
	if !verified {
		s.metrics.RecordLoginFailure(ctx, "wrong_credentials")
		return nil, model.ErrInvalidCredentials
	}
	tokens, err := s.tokenManager.Generate(user)
	if err != nil {
		s.metrics.RecordLoginFailure(ctx, "generate_tokens_failed")
		logger.Error(ctx, "❌ Ошибка при попытке генерации токенов",
			zap.String("email", loginInfo.Email),
			zap.Error(err),
		)
		return nil, err
	}
	logger.Info(ctx, "✅ Пользователь успешно аутентифицировался",
		zap.String("email", loginInfo.Email),
	)
	return tokens, nil
}
