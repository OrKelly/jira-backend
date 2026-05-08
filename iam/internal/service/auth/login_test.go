package auth

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

func (s *ServiceSuite) TestLoginSuccess() {
	loginRequest := model.UserLoginInfo{
		Email:    gofakeit.Email(),
		Password: gofakeit.Word(),
	}
	user := model.User{
		ID:           uuid.New(),
		Email:        loginRequest.Email,
		PasswordHash: gofakeit.Word(),
		FirstName:    gofakeit.FirstName(),
		LastName:     gofakeit.LastName(),
		Patronymic:   lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	tokenPair := model.TokenPair{
		AccessToken:           gofakeit.UUID(),
		RefreshToken:          gofakeit.UUID(),
		AccessTokenExpiresAt:  gofakeit.Date(),
		RefreshTokenExpiresAt: gofakeit.Date(),
	}
	s.metrics.On("RecordLoginRequest", s.ctx).Once()
	s.userRepository.On("GetUserByEmail", s.ctx, loginRequest.Email).Return(&user, nil).Once()
	s.hasher.On("Verify", loginRequest.Password, user.PasswordHash).Return(true, nil).Once()
	s.tokenManager.On("Generate", &user).Return(&tokenPair, nil).Once()
	result, err := s.service.Login(s.ctx, &loginRequest)
	s.NoError(err)
	s.NotNil(result)
	s.Equal(&tokenPair, result)
}

func (s *ServiceSuite) TestLoginUserNotFound() {
	loginRequest := model.UserLoginInfo{
		Email:    gofakeit.Email(),
		Password: gofakeit.Word(),
	}
	s.metrics.On("RecordLoginRequest", s.ctx).Once()
	s.metrics.On("RecordLoginFailure", s.ctx, "wrong_credentials").Once()
	s.userRepository.On("GetUserByEmail", s.ctx, loginRequest.Email).Return(nil, model.ErrUserNotFound).Once()
	result, err := s.service.Login(s.ctx, &loginRequest)
	s.Error(err)
	s.ErrorIs(err, model.ErrInvalidCredentials)
	s.Nil(result)
}

func (s *ServiceSuite) TestLoginInvalidPassword() {
	loginRequest := model.UserLoginInfo{
		Email:    gofakeit.Email(),
		Password: gofakeit.Word(),
	}
	user := model.User{
		ID:           uuid.New(),
		Email:        loginRequest.Email,
		PasswordHash: gofakeit.Word(),
		FirstName:    gofakeit.FirstName(),
		LastName:     gofakeit.LastName(),
		Patronymic:   lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	s.metrics.On("RecordLoginRequest", s.ctx).Once()
	s.metrics.On("RecordLoginFailure", s.ctx, "wrong_credentials").Once()
	s.userRepository.On("GetUserByEmail", s.ctx, loginRequest.Email).Return(&user, nil).Once()
	s.hasher.On("Verify", loginRequest.Password, user.PasswordHash).Return(false, nil).Once()
	result, err := s.service.Login(s.ctx, &loginRequest)
	s.Error(err)
	s.ErrorIs(err, model.ErrInvalidCredentials)
	s.Nil(result)
}

func (s *ServiceSuite) TestLoginGetUserFailure() {
	loginRequest := model.UserLoginInfo{
		Email:    gofakeit.Email(),
		Password: gofakeit.Word(),
	}
	repoErr := gofakeit.Error()
	s.metrics.On("RecordLoginRequest", s.ctx).Once()
	s.metrics.On("RecordLoginFailure", s.ctx, "get_user_by_email_failed").Once()
	s.userRepository.On("GetUserByEmail", s.ctx, loginRequest.Email).Return(nil, repoErr).Once()
	result, err := s.service.Login(s.ctx, &loginRequest)
	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Nil(result)
}

func (s *ServiceSuite) TestLoginVerifyPasswordFailure() {
	loginRequest := model.UserLoginInfo{
		Email:    gofakeit.Email(),
		Password: gofakeit.Word(),
	}
	user := model.User{
		ID:           uuid.New(),
		Email:        loginRequest.Email,
		PasswordHash: gofakeit.Word(),
		FirstName:    gofakeit.FirstName(),
		LastName:     gofakeit.LastName(),
		Patronymic:   lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	hasherErr := gofakeit.Error()
	s.metrics.On("RecordLoginRequest", s.ctx).Once()
	s.metrics.On("RecordLoginFailure", s.ctx, "hash_verify_failed").Once()
	s.userRepository.On("GetUserByEmail", s.ctx, loginRequest.Email).Return(&user, nil).Once()
	s.hasher.On("Verify", loginRequest.Password, user.PasswordHash).Return(false, hasherErr).Once()

	result, err := s.service.Login(s.ctx, &loginRequest)
	s.Error(err)
	s.ErrorIs(err, hasherErr)
	s.Nil(result)
}

func (s *ServiceSuite) TestLoginTokensGenerateFailure() {
	loginRequest := model.UserLoginInfo{
		Email:    gofakeit.Email(),
		Password: gofakeit.Word(),
	}
	user := model.User{
		ID:           uuid.New(),
		Email:        loginRequest.Email,
		PasswordHash: gofakeit.Word(),
		FirstName:    gofakeit.FirstName(),
		LastName:     gofakeit.LastName(),
		Patronymic:   lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	tokenErr := gofakeit.Error()
	s.metrics.On("RecordLoginRequest", s.ctx).Once()
	s.metrics.On("RecordLoginFailure", s.ctx, "generate_tokens_failed").Once()
	s.userRepository.On("GetUserByEmail", s.ctx, loginRequest.Email).Return(&user, nil).Once()
	s.hasher.On("Verify", loginRequest.Password, user.PasswordHash).Return(true, nil).Once()
	s.tokenManager.On("Generate", &user).Return(nil, tokenErr).Once()
	result, err := s.service.Login(s.ctx, &loginRequest)
	s.Error(err)
	s.ErrorIs(err, tokenErr)
	s.Nil(result)
}
