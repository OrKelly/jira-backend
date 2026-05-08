package auth

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
)

func (s *ServiceSuite) TestRegisterSuccess() {
	registerRequest := model.UserRegistrationInfo{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Word(),
		FirstName:  gofakeit.FirstName(),
		LastName:   gofakeit.LastName(),
		Patronymic: lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	createdUser := model.User{
		ID:                  uuid.New(),
		Email:               registerRequest.Email,
		PasswordHash:        registerRequest.Password,
		FirstName:           registerRequest.FirstName,
		LastName:            registerRequest.LastName,
		Patronymic:          registerRequest.Patronymic,
		NotificationMethods: registerRequest.NotificationMethods,
	}
	s.metrics.On("RecordRegisterRequest", s.ctx).Once()
	s.hasher.On("Hash", registerRequest.Password).Return(registerRequest.Password, nil).Once()
	s.userRepository.On("GetUserByEmail", s.ctx, registerRequest.Email).Return(nil, nil).Once()
	s.userRepository.On("CreateUser", s.ctx, mock.Anything).Return(&createdUser, nil).Once()

	result, err := s.service.Register(s.ctx, &registerRequest)
	s.NoError(err)
	s.NotNil(result)
	s.Equal(createdUser.Email, result.Email)
	s.Equal(createdUser.PasswordHash, result.PasswordHash)
	s.Equal(createdUser.FirstName, result.FirstName)
	s.Equal(createdUser.LastName, result.LastName)
	s.Equal(createdUser.Patronymic, result.Patronymic)
	s.Equal(createdUser.NotificationMethods, result.NotificationMethods)
}

func (s *ServiceSuite) TestRegisterEmailAlreadyExists() {
	registerRequest := model.UserRegistrationInfo{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Word(),
		FirstName:  gofakeit.FirstName(),
		LastName:   gofakeit.LastName(),
		Patronymic: lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	existingUser := model.User{
		Email:               registerRequest.Email,
		PasswordHash:        registerRequest.Password,
		FirstName:           registerRequest.FirstName,
		LastName:            registerRequest.LastName,
		Patronymic:          registerRequest.Patronymic,
		NotificationMethods: registerRequest.NotificationMethods,
	}
	s.metrics.On("RecordRegisterRequest", s.ctx).Once()
	s.metrics.On("RecordRegisterFailure", s.ctx, "email_already_registered").Once()
	s.userRepository.On("GetUserByEmail", s.ctx, registerRequest.Email).Return(&existingUser, nil).Once()
	result, err := s.service.Register(s.ctx, &registerRequest)
	s.Error(err)
	s.ErrorIs(err, model.ErrUserAlreadyExists)
	s.Nil(result)
}

func (s *ServiceSuite) TestRegisterCheckUserByEmailFail() {
	registerRequest := model.UserRegistrationInfo{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Word(),
		FirstName:  gofakeit.FirstName(),
		LastName:   gofakeit.LastName(),
		Patronymic: lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	repoErr := gofakeit.Error()
	s.metrics.On("RecordRegisterRequest", s.ctx).Once()
	s.metrics.On("RecordRegisterFailure", s.ctx, "check_user_by_email_fail").Once()
	s.userRepository.On("GetUserByEmail", s.ctx, registerRequest.Email).Return(nil, repoErr).Once()

	result, err := s.service.Register(s.ctx, &registerRequest)
	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Nil(result)
}

func (s *ServiceSuite) TestRegisterPasswordHashFail() {
	registerRequest := model.UserRegistrationInfo{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Word(),
		FirstName:  gofakeit.FirstName(),
		LastName:   gofakeit.LastName(),
		Patronymic: lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	hashErr := gofakeit.Error()
	s.userRepository.On("GetUserByEmail", s.ctx, registerRequest.Email).Return(nil, nil).Once()
	s.metrics.On("RecordRegisterRequest", s.ctx).Once()
	s.metrics.On("RecordRegisterFailure", s.ctx, "hash_failed").Once()
	s.hasher.On("Hash", registerRequest.Password).Return("", hashErr).Once()

	result, err := s.service.Register(s.ctx, &registerRequest)
	s.Error(err)
	s.ErrorIs(err, hashErr)
	s.Nil(result)
}

func (s *ServiceSuite) TestRegisterSaveUserFail() {
	registerRequest := model.UserRegistrationInfo{
		Email:      gofakeit.Email(),
		Password:   gofakeit.Word(),
		FirstName:  gofakeit.FirstName(),
		LastName:   gofakeit.LastName(),
		Patronymic: lo.ToPtr(gofakeit.MiddleName()),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	repoErr := gofakeit.Error()
	s.metrics.On("RecordRegisterRequest", s.ctx).Once()
	s.metrics.On("RecordRegisterFailure", s.ctx, "save_failed").Once()
	s.hasher.On("Hash", registerRequest.Password).Return(registerRequest.Password, nil).Once()
	s.userRepository.On("GetUserByEmail", s.ctx, registerRequest.Email).Return(nil, nil).Once()
	s.userRepository.On("CreateUser", s.ctx, mock.Anything).Return(nil, repoErr).Once()

	result, err := s.service.Register(s.ctx, &registerRequest)
	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Nil(result)
}
