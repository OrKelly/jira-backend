package model

import (
	"github.com/google/uuid"
	"time"
)

// RepositoryUser информация о пользователе из БД
type RepositoryUser struct {
	ID           string    `db:"id"`
	FirstName    string    `db:"first_name"`
	LastName     string    `db:"last_name"`
	Patronymic   *string   `db:"patronymic"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// RepositoryNotificationMethod информация о канале уведомления пользователя из БД
type RepositoryNotificationMethod struct {
	ID       int64     `db:"id"`
	UserUUID uuid.UUID `db:"user_id"`
	Provider string    `db:"provider_name"`
	Source   string    `db:"source"`
}
