package auth

import (
	"github.com/OrKelly/jira-backend/iam/internal/metrics"
	"github.com/OrKelly/jira-backend/iam/internal/password"
	"github.com/OrKelly/jira-backend/iam/internal/repository"
	def "github.com/OrKelly/jira-backend/iam/internal/service"
	"github.com/OrKelly/jira-backend/iam/internal/token"
)

var _ def.AuthService = (*service)(nil)

type service struct {
	userRepository repository.UserRepository
	tokenManager   token.Manager
	hasher         password.Hasher
	metrics        metrics.AuthMetrics
}

// NewService возвращает сервис аутентификации
func NewService(
	userRepository repository.UserRepository,
	tokenManager token.Manager,
	hasher password.Hasher,
	metrics metrics.AuthMetrics,
) *service {
	return &service{userRepository, tokenManager, hasher, metrics}
}
