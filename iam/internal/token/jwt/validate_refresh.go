package jwt

import (
	"fmt"
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func (m *manager) ValidateRefresh(token string) (*model.Claims, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("неожиданный алгоритм подписи: %v", token.Header["alg"])
		}
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, model.ErrInvalidRefreshToken
		}

		return []byte(m.cfg.RefreshTokenSecret()), nil
	})

	if err != nil || !parsedToken.Valid {
		return nil, model.ErrInvalidRefreshToken
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, model.ErrInvalidRefreshToken
	}

	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != "refresh" {
		return nil, model.ErrInvalidRefreshToken
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return nil, model.ErrInvalidRefreshToken
	}

	parsedUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, model.ErrInvalidRefreshToken
	}

	return &model.Claims{
		UserID: parsedUUID,
	}, nil
}
