package user

import (
	"github.com/OrKelly/jira-backend/iam/internal/repository"
	def "github.com/OrKelly/jira-backend/iam/internal/service"
)

var _ def.UserService = (*service)(nil)

type service struct {
	userRepo repository.UserRepository
}

// NewService инициализирует сервис для работы с пользователями
func NewService(userRepo repository.UserRepository) *service {
	return &service{userRepo}
}
