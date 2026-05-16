package postgres

import (
	def "github.com/OrKelly/jira-backend/project/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ def.StatusRepository = (*repository)(nil)

type repository struct {
	con *pgxpool.Pool
}

// NewRepository инициализирует репозиторий для работы со статусами
func NewRepository(con *pgxpool.Pool) *repository {
	return &repository{con: con}
}
