package converter

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	userV1 "github.com/OrKelly/jira-backend/shared/pkg/proto/user/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// FromModelUserToProtoUser конвертирует доменную модель юзера в прото
func FromModelUserToProtoUser(user *model.User) *userV1.UserInfo {
	notificationMethods := make([]*userV1.NotificationMethod, len(user.NotificationMethods))
	for i, method := range user.NotificationMethods {
		notificationMethods[i] = FromModelNotificationMethodToProtoNotificationMethod(&method)
	}
	return &userV1.UserInfo{
		UserUuid:            user.ID.String(),
		Email:               user.Email,
		FirstName:           user.FirstName,
		LastName:            user.LastName,
		Patronymic:          lo.FromPtr(user.Patronymic),
		CreatedAt:           timestamppb.New(user.CreatedAt),
		NotificationMethods: notificationMethods,
	}
}

// FromModelNotificationMethodToProtoNotificationMethod конвертирует доменную модель канала уведомлений в прото
func FromModelNotificationMethodToProtoNotificationMethod(method *model.NotificationMethod) *userV1.NotificationMethod {
	return &userV1.NotificationMethod{
		Provider: method.Provider,
		Source:   method.Source,
	}
}
