package settings

import (
	"context"

	"github.com/sethvargo/go-envconfig"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/ex"
)

const (
	ErrInvalidConfig ex.Error = "invalid config"
)

type Jaeger struct {
	Endpoint string `env:"JAEGER_ENDPOINT" json:"endpoint"`
}

type Gateway struct {
	Address string `env:"GATEWAY_ADDR,default=http://localhost:8888" json:"address"`
}

type Postgres struct {
	DSN string `env:"POSTGRES_URL,default=postgres://user:password@localhost:5432/db?sslmode=disable" json:"dsn"`
}

type Redis struct {
	Address string `env:"REDIS_ADDR,default=localhost:6379" json:"address"`
}

type Server struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Jaeger  Jaeger `json:"jaeger"`
}

type PubSub struct {
	pubsub.Config
}

type Settings struct {
	Gateway  Gateway  `json:"gateway"`
	Redis    Redis    `json:"redis"`
	Postgres Postgres `json:"postgres"`
	Server   Server   `json:"server"`
	PubSub   PubSub   `json:"pubsub"`
}

func New() (*Settings, error) {
	settings := new(Settings)

	err := envconfig.Process(context.Background(), settings)
	if err != nil {
		return nil, ErrInvalidConfig.Because(err)
	}

	settings.PubSub = PubSub{
		Config: pubsub.Config{
			Outbox: pubsub.OutboxTopicsConfig{
				Topic: "events_to_forward",
			},
			Events: pubsub.EventsTopicsConfig{
				Topic:    "events",
				Internal: "internal-events.svc-tickets",
			},
			Commands: pubsub.CommandsTopicsConfig{
				Topic: "commands",
			},
		},
	}

	settings.Server = Server{
		Name:    "tickets",
		Address: ":8080",
		Jaeger:  settings.Server.Jaeger,
	}

	return settings, nil
}

func Must() *Settings {
	settings, err := New()
	if err != nil {
		panic(err)
	}

	return settings
}
