package redis

import (
	"github.com/redis/go-redis/v9"
)

func Driver(config Config) (*redis.Client, error) {
	err := config.Validate()
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	opts := new(redis.Options)
	opts.Addr = config.Address

	return redis.NewClient(opts), nil
}

func Must(config Config) *redis.Client {
	driver, err := Driver(config)
	if err != nil {
		panic(err)
	}

	return driver
}
