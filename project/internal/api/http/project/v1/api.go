package v1

import "github.com/OrKelly/jira-backend/project/internal/service"

type api struct {
	projectService service.ProjectService
	statusService  service.StatusService
}

// NewApi инициализирует api проекта
func NewApi(projectService service.ProjectService, statusService service.StatusService) *api {
	return &api{projectService, statusService}
}
