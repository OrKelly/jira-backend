package converter

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	authV1 "github.com/OrKelly/jira-backend/shared/pkg/openapi/iam/v1"
)

func FromRegisterRequestToRequestModel(req *authV1.RegisterRequest) *model.UserRegistrationInfo {
	notificationMethods := make([]model.NotificationMethod, len(req.NotificationMethods))
	for i, method := range req.NotificationMethods {
		notificationMethods[i] = FromRequestNotificationMethodToNotificationMethodModel(method)
	}
	return &model.UserRegistrationInfo{
		Email:               req.Email,
		FirstName:           req.FirstName,
		LastName:            req.LastName,
		Password:            req.Password,
		NotificationMethods: notificationMethods,
	}
}

func FromRequestNotificationMethodToNotificationMethodModel(method authV1.NotificationMethod) model.NotificationMethod {
	return model.NotificationMethod{
		Provider: string(method.Provider),
		Source:   method.Source,
	}
}

func FromLoginRequestToRequestModel(req *authV1.LoginRequest) *model.UserLoginInfo {
	return &model.UserLoginInfo{
		Email:    req.Email,
		Password: req.Password,
	}
}

func FromTokenPairModelToResponse(tokenPair *model.TokenPair) authV1.Tokens {
	return authV1.Tokens{
		AccessToken:           tokenPair.AccessToken,
		RefreshToken:          tokenPair.RefreshToken,
		AccessTokenExpiresIn:  authV1.NewOptInt(int(tokenPair.AccessTokenTTL())),
		RefreshTokenExpiresIn: authV1.NewOptInt(int(tokenPair.RefreshTokenTTL())),
	}
}
