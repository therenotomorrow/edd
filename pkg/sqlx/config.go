package sqlx

import (
	"github.com/therenotomorrow/edd/pkg/validate"
	"github.com/therenotomorrow/ex"
)

const (
	ErrInvalidConfig ex.Error = "invalid config"
	ErrInvalidDSN    ex.Error = "invalid dsn"
)

type Config struct {
	DSN string `json:"dsn" validate:"required,postgres_dsn"`
}

func (c Config) Validate() error {
	err := validate.Struct(c)
	if err != nil {
		return ErrInvalidDSN.Because(err)
	}

	return nil
}
