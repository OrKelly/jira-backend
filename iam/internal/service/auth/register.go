package auth

import (
	"context"
	"errors"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Register метод регистрации пользователя
func (s *service) Register(ctx context.Context, registrationInfo *model.UserRegistrationInfo) (*model.User, error) {
	s.metrics.RecordRegisterRequest(ctx)
	existingUser, err := s.userRepository.GetUserByEmail(ctx, registrationInfo.Email)
	if err != nil && !errors.Is(err, model.ErrUserNotFound) {
		s.metrics.RecordRegisterFailure(ctx, "check_user_by_email_fail")
		logger.Error(ctx, "❌ Ошибка при поиске пользователя по email",
			zap.String("email", registrationInfo.Email),
			zap.Error(err))
		return nil, err
	}
	if existingUser != nil {
		s.metrics.RecordRegisterFailure(ctx, "email_already_registered")
		return nil, model.ErrUserAlreadyExists
	}
	passwordHash, err := s.hasher.Hash(registrationInfo.Password)
	if err != nil {
		s.metrics.RecordRegisterFailure(ctx, "hash_failed")
		logger.Error(ctx, "❌ Ошибка при хэшировании пароля",
			zap.String("email", registrationInfo.Email),
			zap.Error(err))
		return nil, err
	}
	user := &model.User{
		ID:                  uuid.New(),
		Email:               registrationInfo.Email,
		FirstName:           registrationInfo.FirstName,
		LastName:            registrationInfo.LastName,
		Patronymic:          registrationInfo.Patronymic,
		PasswordHash:        passwordHash,
		NotificationMethods: registrationInfo.NotificationMethods,
	}
	createdUser, err := s.userRepository.CreateUser(ctx, user)
	if err != nil {
		s.metrics.RecordRegisterFailure(ctx, "save_failed")
		logger.Error(ctx, "❌ Ошибка при создании пользователя в БД",
			zap.String("email", registrationInfo.Email),
			zap.Error(err))
		return nil, err
	}
	logger.Info(ctx, "✅ Пользователь успешно зарегистрирован",
		zap.String("user_uuid", user.ID.String()),
		zap.String("email", user.Email),
	)
	return createdUser, nil
}
