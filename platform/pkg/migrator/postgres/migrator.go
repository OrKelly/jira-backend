package postgres

import (
	"database/sql"
	def "github.com/OrKelly/jira-backend/platform/pkg/migrator"
	"github.com/pressly/goose/v3"
)

var _ def.Migrator = (*Migrator)(nil)

type Migrator struct {
	db            *sql.DB
	migrationsDir string
}

func NewMigrator(db *sql.DB, migrationsDir string) *Migrator {
	return &Migrator{
		db:            db,
		migrationsDir: migrationsDir,
	}
}

func (m *Migrator) Up() error {
	err := goose.Up(m.db, m.migrationsDir)
	if err != nil {
		return err
	}

	return nil
}
