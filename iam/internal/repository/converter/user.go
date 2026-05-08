package converter

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	repoModel "github.com/OrKelly/jira-backend/iam/internal/repository/model"
	"github.com/google/uuid"
)

// FromUserModelToRepositoryUserModel конвертирует из доменной в репо модель пользователя
func FromUserModelToRepositoryUserModel(user *model.User) *repoModel.RepositoryUser {
	return &repoModel.RepositoryUser{
		ID:           user.ID.String(),
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}

// ToModelUserFromRepositoryUserModel конвертирует из репо в доменную модель пользователя
func ToModelUserFromRepositoryUserModel(
	repoUser *repoModel.RepositoryUser,
	notificationMethods []model.NotificationMethod,
) (*model.User, error) {
	userUUID, err := uuid.Parse(repoUser.ID)
	if err != nil {
		return nil, err
	}
	return &model.User{
		ID:                  userUUID,
		FirstName:           repoUser.FirstName,
		LastName:            repoUser.LastName,
		Email:               repoUser.Email,
		PasswordHash:        repoUser.PasswordHash,
		NotificationMethods: notificationMethods,
		CreatedAt:           repoUser.CreatedAt,
		UpdatedAt:           repoUser.UpdatedAt,
	}, nil
}

// FromNotificationMethodToRepositoryNotificationMethodModel конвертирует из доменной в репо модель канал уведомлений
func FromNotificationMethodToRepositoryNotificationMethodModel(
	method model.NotificationMethod,
) *repoModel.RepositoryNotificationMethod {
	return &repoModel.RepositoryNotificationMethod{
		Provider: method.Provider,
		Source:   method.Source,
	}
}

// FromNotificationMethodRepositoryToNotificationMethodModel конвертирует из репо в доменную модель канал уведомлений
func FromNotificationMethodRepositoryToNotificationMethodModel(
	repoMethod repoModel.RepositoryNotificationMethod,
) *model.NotificationMethod {
	return &model.NotificationMethod{
		Provider: repoMethod.Provider,
		Source:   repoMethod.Source,
	}
}
