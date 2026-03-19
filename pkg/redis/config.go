package redis

import "github.com/therenotomorrow/ex"

const (
	ErrInvalidConfig  ex.Error = "invalid config"
	ErrMissingAddress ex.Error = "missing address"
)

type Config struct {
	Address string
}

func (c Config) Validate() error {
	if c.Address == "" {
		return ErrMissingAddress
	}

	return nil
}
