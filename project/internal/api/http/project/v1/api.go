package v1

import "github.com/OrKelly/jira-backend/project/internal/service"

type api struct {
	service service.ProjectService
}

// NewApi инициализирует api проекта
func NewApi(s service.ProjectService) *api {
	return &api{s}
}
