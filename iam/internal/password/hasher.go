package password

// Hasher интерфейс хэшера паролей
type Hasher interface {
	Hash(password string) (string, error)
	Verify(password, hashedPassword string) (bool, error)
}
