package v1

import (
	"github.com/OrKelly/jira-backend/iam/internal/service"
	authV1 "github.com/OrKelly/jira-backend/shared/pkg/proto/auth/v1"
)

type api struct {
	authV1.UnimplementedAuthServiceServer

	service service.AuthService
}

// NewApi инициализирует GRPC api аутентификации
func NewApi(service service.AuthService) authV1.AuthServiceServer {
	return &api{service: service}
}
