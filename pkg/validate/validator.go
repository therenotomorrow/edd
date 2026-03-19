package validate

import (
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/therenotomorrow/ex"
)

const (
	ErrRegisterPostgresDSNValidator ex.Error = "cannot register 'postgres_dsn' validator"
)

func RegisterPostgresDSN(v *validator.Validate) error {
	err := v.RegisterValidation("postgres_dsn", func(fl validator.FieldLevel) bool {
		dsn := fl.Field().String()
		_, err := pgx.ParseConfig(dsn)

		return err == nil
	})
	if err != nil {
		return ErrRegisterPostgresDSNValidator.Because(err)
	}

	return nil
}

var (
	validate = sync.OnceValue(newValidate)

	Var    = validate().Var
	Struct = validate().Struct
)

func newValidate() *validator.Validate {
	val := validator.New()
	err := RegisterPostgresDSN(val)

	return ex.Critical(val, err)
}
