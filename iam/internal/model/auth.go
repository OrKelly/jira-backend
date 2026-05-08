package model

// UserRegistrationInfo данные регистрации пользователя
type UserRegistrationInfo struct {
	Email               string
	FirstName           string
	LastName            string
	Patronymic          *string
	Password            string
	NotificationMethods []NotificationMethod
}

// UserLoginInfo данные аутентификации пользователя
type UserLoginInfo struct {
	Email    string
	Password string
}
