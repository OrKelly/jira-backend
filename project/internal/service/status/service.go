package status

import (
	"github.com/OrKelly/jira-backend/project/internal/repository"
	def "github.com/OrKelly/jira-backend/project/internal/service"
)

var _ def.StatusService = (*service)(nil)

type service struct {
	statusRepository repository.StatusRepository
}

// NewService инициализирует сервис для работы со статусами
func NewService(statusRepository repository.StatusRepository) *service {
	return &service{statusRepository: statusRepository}
}
