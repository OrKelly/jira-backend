package auth

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
)

func (s *ServiceSuite) TestValidateTokenSuccess() {
	token := gofakeit.UUID()
	claims := model.Claims{
		UserID: uuid.New(),
		Email:  gofakeit.Email(),
	}
	s.tokenManager.On("ValidateAccess", token).Return(&claims, nil).Once()
	result, err := s.service.ValidateToken(s.ctx, token)
	s.Nil(err)
	s.NotNil(result)
	s.Equal(claims.UserID, result.ID)
}

func (s *ServiceSuite) TestValidateTokenFail() {
	token := gofakeit.UUID()
	tokenErr := gofakeit.Error()
	s.tokenManager.On("ValidateAccess", token).Return(nil, tokenErr).Once()
	result, err := s.service.ValidateToken(s.ctx, token)
	s.NotNil(err)
	s.ErrorIs(err, tokenErr)
	s.Nil(result)
}
