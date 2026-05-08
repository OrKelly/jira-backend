package postgres

import (
	def "github.com/OrKelly/jira-backend/iam/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ def.UserRepository = (*repository)(nil)

type repository struct {
	con *pgxpool.Pool
}

// NewRepository инициализирует postgres репозиторий
func NewRepository(con *pgxpool.Pool) *repository {
	return &repository{
		con: con,
	}
}
