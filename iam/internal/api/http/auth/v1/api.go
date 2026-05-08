package v1

import "github.com/OrKelly/jira-backend/iam/internal/service"

type api struct {
	service service.AuthService
}

// NewApi инициализирует HTTP api для аутентификации
func NewApi(service service.AuthService) *api {
	return &api{service}
}
