package repository

import (
	"context"
	"github.com/OrKelly/jira-backend/iam/internal/model"
)

// UserRepository интерфейс репозитория для работы с пользователями
type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) (*model.User, error)
	GetUserByUUID(ctx context.Context, userUUID string) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
}
