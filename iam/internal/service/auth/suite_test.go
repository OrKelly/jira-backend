package auth

import (
	"context"
	metricsMocks "github.com/OrKelly/jira-backend/iam/internal/metrics/mocks"
	hasherMocks "github.com/OrKelly/jira-backend/iam/internal/password/mocks"
	repoMocks "github.com/OrKelly/jira-backend/iam/internal/repository/mocks"
	tokenMocks "github.com/OrKelly/jira-backend/iam/internal/token/mocks"
	"github.com/OrKelly/jira-backend/platform/pkg/logger"
	"github.com/stretchr/testify/suite"
	"testing"
)

type ServiceSuite struct {
	suite.Suite

	ctx context.Context

	userRepository *repoMocks.UserRepository

	tokenManager *tokenMocks.Manager

	hasher *hasherMocks.Hasher

	metrics *metricsMocks.AuthMetrics

	service *service
}

func (s *ServiceSuite) SetupTest() {
	logger.SetNopLogger()
	s.ctx = context.Background()
	s.userRepository = &repoMocks.UserRepository{}
	s.tokenManager = &tokenMocks.Manager{}
	s.hasher = &hasherMocks.Hasher{}
	s.metrics = &metricsMocks.AuthMetrics{}
	s.service = &service{
		userRepository: s.userRepository,
		tokenManager:   s.tokenManager,
		hasher:         s.hasher,
		metrics:        s.metrics,
	}
}

func (s *ServiceSuite) TearDownTest() {}

func TestServiceIntegration(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
