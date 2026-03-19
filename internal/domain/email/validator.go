package email

import (
	"sync"

	"github.com/therenotomorrow/ex"
)

const (
	ErrParseEmail     ex.Error = "cannot parse email"
	ErrUnmarshalEmail ex.Error = "unmarshal email error"
	ErrInvalidEmail   ex.Error = "invalid email"
)

var (
	validator Validator
	once      = sync.Once{}
)

type Validator interface {
	Validate(raw string) (bool, error)
}

func SetValidator(v Validator) {
	once.Do(func() {
		validator = v
	})
}
