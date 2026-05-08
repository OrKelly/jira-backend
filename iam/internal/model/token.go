package model

import (
	"github.com/google/uuid"
	"time"
)

// TokenPair токены доступа для пользователя
type TokenPair struct {
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_in"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
}

// AccessTokenTTL возвращает секунды до истечения access токена
func (tp *TokenPair) AccessTokenTTL() int64 {
	ttl := time.Until(tp.AccessTokenExpiresAt).Seconds()
	if ttl < 0 {
		return 0
	}
	return int64(ttl)
}

// RefreshTokenTTL возвращает секунды до истечения refresh токена
func (tp *TokenPair) RefreshTokenTTL() int64 {
	ttl := time.Until(tp.RefreshTokenExpiresAt).Seconds()
	if ttl < 0 {
		return 0
	}
	return int64(ttl)
}

// Claims содержит информацию о пользователе из токена
type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
}
