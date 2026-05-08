package v1

import (
	"github.com/OrKelly/jira-backend/iam/internal/service"
	userV1 "github.com/OrKelly/jira-backend/shared/pkg/proto/user/v1"
)

type api struct {
	userV1.UnimplementedUserServiceServer

	service service.UserService
}

// NewApi инициализирует новый API для работы с пользователями
func NewApi(service service.UserService) *api {
	return &api{service: service}
}
