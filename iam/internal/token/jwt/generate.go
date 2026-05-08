package jwt

import (
	"github.com/OrKelly/jira-backend/iam/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

func (m *manager) Generate(user *model.User) (*model.TokenPair, error) {
	accessToken, accessExpiresAt, err := m.generateAccessToken(user)
	if err != nil {
		return nil, err
	}

	refreshToken, refreshExpiresAt, err := m.generateRefreshToken(user)
	if err != nil {
		return nil, err
	}
	return &model.TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessExpiresAt,
		RefreshTokenExpiresAt: refreshExpiresAt,
	}, nil
}

func (m *manager) generateAccessToken(user *model.User) (string, time.Time, error) {
	expiresAt := time.Now().Add(m.cfg.AccessTokenTTL())

	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"exp":     expiresAt.Unix(),
		"iat":     time.Now().Unix(),
		"type":    "access",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(m.cfg.AccessTokenSecret()))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}

func (m *manager) generateRefreshToken(user *model.User) (string, time.Time, error) {
	expiresAt := time.Now().Add(m.cfg.RefreshTokenTTL())

	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"exp":     expiresAt.Unix(),
		"iat":     time.Now().Unix(),
		"type":    "refresh",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(m.cfg.RefreshTokenSecret()))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}
