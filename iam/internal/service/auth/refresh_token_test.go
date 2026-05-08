package auth

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
)

func (s *ServiceSuite) TestRefreshTokenSuccess() {
	refreshToken := gofakeit.UUID()
	claims := model.Claims{
		UserID: uuid.New(),
		Email:  gofakeit.Email(),
	}
	user := model.User{
		ID:    claims.UserID,
		Email: claims.Email,
	}
	tokenPair := model.TokenPair{
		AccessToken:           gofakeit.UUID(),
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  gofakeit.Date(),
		RefreshTokenExpiresAt: gofakeit.Date(),
	}
	s.tokenManager.On("ValidateRefresh", refreshToken).Return(&claims, nil).Once()
	s.userRepository.On("GetUserByUUID", s.ctx, claims.UserID.String()).Return(&user, nil).Once()
	s.tokenManager.On("Generate", &user).Return(&tokenPair, nil).Once()
	result, err := s.service.RefreshToken(s.ctx, refreshToken)
	s.Nil(err)
	s.NotNil(result)
	s.Equal(&tokenPair, result)
}

func (s *ServiceSuite) TestRefreshTokenRefreshNotValid() {
	refreshToken := gofakeit.UUID()
	s.tokenManager.On("ValidateRefresh", refreshToken).Return(nil, model.ErrInvalidRefreshToken).Once()
	result, err := s.service.RefreshToken(s.ctx, refreshToken)
	s.NotNil(err)
	s.ErrorIs(err, model.ErrInvalidRefreshToken)
	s.Nil(result)
}

func (s *ServiceSuite) TestRefreshTokenUserNotFound() {
	refreshToken := gofakeit.UUID()
	claims := model.Claims{
		UserID: uuid.New(),
		Email:  gofakeit.Email(),
	}
	s.tokenManager.On("ValidateRefresh", refreshToken).Return(&claims, nil).Once()
	s.userRepository.On("GetUserByUUID", s.ctx, claims.UserID.String()).Return(nil, model.ErrUserNotFound).Once()
	result, err := s.service.RefreshToken(s.ctx, refreshToken)
	s.NotNil(err)
	s.ErrorIs(err, model.ErrUserNotFound)
	s.Nil(result)
}

func (s *ServiceSuite) TestRefreshValidateTokenFailure() {
	refreshToken := gofakeit.UUID()
	tokenErr := gofakeit.Error()
	s.tokenManager.On("ValidateRefresh", refreshToken).Return(nil, tokenErr).Once()
	result, err := s.service.RefreshToken(s.ctx, refreshToken)
	s.NotNil(err)
	s.ErrorIs(err, tokenErr)
	s.Nil(result)
}

func (s *ServiceSuite) TestRefreshGetUserByUUIDFailure() {
	refreshToken := gofakeit.UUID()
	claims := model.Claims{
		UserID: uuid.New(),
		Email:  gofakeit.Email(),
	}
	repoErr := gofakeit.Error()
	s.tokenManager.On("ValidateRefresh", refreshToken).Return(&claims, nil).Once()
	s.userRepository.On("GetUserByUUID", s.ctx, claims.UserID.String()).Return(nil, repoErr).Once()
	result, err := s.service.RefreshToken(s.ctx, refreshToken)
	s.NotNil(err)
	s.ErrorIs(err, repoErr)
	s.Nil(result)
}

func (s *ServiceSuite) TestRefreshGenerateTokenPairFailure() {
	refreshToken := gofakeit.UUID()
	claims := model.Claims{
		UserID: uuid.New(),
		Email:  gofakeit.Email(),
	}
	user := model.User{
		ID:    claims.UserID,
		Email: claims.Email,
	}
	tokenErr := gofakeit.Error()
	s.tokenManager.On("ValidateRefresh", refreshToken).Return(&claims, nil).Once()
	s.userRepository.On("GetUserByUUID", s.ctx, claims.UserID.String()).Return(&user, nil).Once()
	s.tokenManager.On("Generate", &user).Return(nil, tokenErr).Once()
	result, err := s.service.RefreshToken(s.ctx, refreshToken)
	s.NotNil(err)
	s.ErrorIs(err, tokenErr)
	s.Nil(result)
}
