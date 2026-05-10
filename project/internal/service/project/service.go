package project

import (
	"github.com/OrKelly/jira-backend/project/internal/repository"
	def "github.com/OrKelly/jira-backend/project/internal/service"
)

var _ def.ProjectService = (*service)(nil)

type service struct {
	projectRepository repository.ProjectRepository
}

// NewService инициализирует сервис проектов
func NewService(projectRepository repository.ProjectRepository) *service {
	return &service{projectRepository: projectRepository}
}
