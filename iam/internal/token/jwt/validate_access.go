package jwt

import (
	"fmt"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func (m *manager) ValidateAccess(token string) (*model.Claims, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("неожиданный алгоритм подписи: %v", token.Header["alg"])
		}
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, model.ErrInvalidAccessToken
		}

		return []byte(m.cfg.AccessTokenSecret()), nil
	})

	if err != nil || !parsedToken.Valid {
		return nil, model.ErrInvalidAccessToken
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, model.ErrInvalidAccessToken
	}

	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != "access" {
		return nil, model.ErrInvalidAccessToken
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return nil, model.ErrInvalidAccessToken
	}

	parsedUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, model.ErrInvalidAccessToken
	}
	email, ok := claims["email"].(string)
	if !ok {
		return nil, model.ErrInvalidAccessToken
	}

	return &model.Claims{
		UserID: parsedUUID,
		Email:  email,
	}, nil
}
