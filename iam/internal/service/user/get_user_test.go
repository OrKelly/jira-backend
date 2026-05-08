package user

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

func (s *ServiceSuite) TestGetUserSuccess() {
	user := model.User{
		ID:           uuid.New(),
		Email:        gofakeit.Email(),
		FirstName:    gofakeit.FirstName(),
		LastName:     gofakeit.LastName(),
		Patronymic:   lo.ToPtr(gofakeit.MiddleName()),
		CreatedAt:    gofakeit.Date(),
		UpdatedAt:    gofakeit.Date(),
		PasswordHash: gofakeit.Word(),
		NotificationMethods: []model.NotificationMethod{
			{
				Provider: gofakeit.Word(),
				Source:   gofakeit.Word(),
			},
		},
	}
	s.userRepository.On("GetUserByUUID", s.ctx, user.ID.String()).Return(&user, nil).Once()
	result, err := s.service.GetUser(s.ctx, user.ID.String())
	s.NoError(err)
	s.NotNil(result)
	s.Equal(&user, result)
}

func (s *ServiceSuite) TestGetUserNotFound() {
	userID := gofakeit.UUID()
	s.userRepository.On("GetUserByUUID", s.ctx, userID).Return(nil, model.ErrUserNotFound)
	result, err := s.service.GetUser(s.ctx, userID)
	s.Error(err)
	s.ErrorIs(err, model.ErrUserNotFound)
	s.Nil(result)
}

func (s *ServiceSuite) TestGetUserRepoFailure() {
	userID := gofakeit.UUID()
	repoErr := gofakeit.Error()
	s.userRepository.On("GetUserByUUID", s.ctx, userID).Return(nil, repoErr)
	result, err := s.service.GetUser(s.ctx, userID)
	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Nil(result)
}
