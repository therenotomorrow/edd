package redis

import "github.com/redis/go-redis/v9"

type Redis struct {
	*redis.Client
}

func New(driver *redis.Client) *Redis {
	return &Redis{Client: driver}
}
