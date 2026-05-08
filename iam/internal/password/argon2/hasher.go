package argon2

import def "github.com/OrKelly/jira-backend/iam/internal/password"

var _ def.Hasher = (*hasher)(nil)

// Argon2Params параметры для Argon2id
type Argon2Params struct {
	Time    uint32 // количество итераций
	Memory  uint32 // объем памяти в KiB
	Threads uint8  // количество потоков
	KeyLen  uint32 // длина выходного ключа
	SaltLen uint32 // длина соли
}

type hasher struct {
	params Argon2Params
}

func defaultArgon2Params() Argon2Params {
	return Argon2Params{
		Time:    1,
		Memory:  2 * 1024,
		Threads: 4,
		KeyLen:  32,
		SaltLen: 16,
	}
}

// NewArgon2Hasher создает argon хэшер с дефолтными параметрами
func NewArgon2Hasher() *hasher {
	return &hasher{
		params: defaultArgon2Params(),
	}
}

// NewArgon2HasherWithParams создает argon хэшер с кастомными параметрами
func NewArgon2HasherWithParams(params Argon2Params) *hasher {
	return &hasher{
		params: params,
	}
}
