package service

import (
	"context"
	"github.com/OrKelly/jira-backend/iam/internal/model"
)

// AuthService интерфейс сервиса для аутентификации и авторизации
type AuthService interface {
	RefreshToken(ctx context.Context, refreshToken string) (*model.TokenPair, error)
	ValidateToken(ctx context.Context, token string) (*model.User, error)
	Register(ctx context.Context, registrationInfo *model.UserRegistrationInfo) (*model.User, error)
	Login(ctx context.Context, loginInfo *model.UserLoginInfo) (*model.TokenPair, error)
}

// UserService интерфейс сервиса для работы с пользователями
type UserService interface {
	GetUser(ctx context.Context, userUUID string) (*model.User, error)
}
