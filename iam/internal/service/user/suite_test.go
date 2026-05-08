package user

import (
	"context"
	repoMocks "github.com/OrKelly/jira-backend/iam/internal/repository/mocks"
	"github.com/stretchr/testify/suite"
	"testing"
)

type ServiceSuite struct {
	suite.Suite

	ctx context.Context

	userRepository *repoMocks.UserRepository

	service *service
}

func (s *ServiceSuite) SetupSuite() {
	s.ctx = context.Background()
	s.userRepository = &repoMocks.UserRepository{}
	s.service = &service{
		userRepo: s.userRepository,
	}
}

func (s *ServiceSuite) TearDownSuite() {}

func TestServiceIntegration(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
