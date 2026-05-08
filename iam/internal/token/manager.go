package token

import "github.com/OrKelly/jira-backend/iam/internal/model"

// Manager интерфейс для управления токенами
type Manager interface {
	Generate(user *model.User) (*model.TokenPair, error)
	ValidateAccess(token string) (*model.Claims, error)
	ValidateRefresh(token string) (*model.Claims, error)
}
