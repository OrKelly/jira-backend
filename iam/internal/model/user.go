package model

import (
	"github.com/google/uuid"
	"time"
)

// User информация о пользователе системы
type User struct {
	ID                  uuid.UUID
	Email               string
	PasswordHash        string
	FirstName           string
	LastName            string
	Patronymic          *string
	NotificationMethods []NotificationMethod
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// NotificationMethod канал уведомлений пользователя
type NotificationMethod struct {
	Provider string
	Source   string
}
