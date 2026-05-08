package jwt

import (
	def "github.com/OrKelly/jira-backend/iam/internal/token"
	"time"
)

var _ def.Manager = (*manager)(nil)

type Config interface {
	AccessTokenSecret() string
	RefreshTokenSecret() string
	AccessTokenTTL() time.Duration
	RefreshTokenTTL() time.Duration
}

type manager struct {
	cfg Config
}

// NewManager создает менеджер JWT токенов
func NewManager(cfg Config) *manager {
	return &manager{
		cfg: cfg,
	}
}
