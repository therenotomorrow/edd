package uuid

import (
	"sync"

	"github.com/therenotomorrow/ex"
)

const (
	ErrParseUUID     ex.Error = "cannot parse uuid"
	ErrUnmarshalUUID ex.Error = "unmarshal uuid error"
	ErrInvalidUUID   ex.Error = "invalid uuid"
)

var (
	generator Generator
	once      = sync.Once{}
)

type Generator interface {
	Generate() (string, error)
	Validate(raw string) (bool, error)
}

func SetGenerator(g Generator) {
	once.Do(func() {
		generator = g
	})
}
