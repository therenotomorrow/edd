package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/domain/email"
	"github.com/therenotomorrow/edd/internal/domain/uuid"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub/postgres"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub/redis"
	pubsub "github.com/therenotomorrow/edd/internal/infrastructure/pubsub/watermill"
	"github.com/therenotomorrow/edd/internal/settings"
	"github.com/therenotomorrow/ex"
)

type PubSub struct {
	config           *settings.PubSub
	deps             *Dependencies
	router           *message.Router
	commandBus       *cqrs.CommandBus
	commandProcessor *cqrs.CommandProcessor
	eventBus         *cqrs.EventBus
	eventProcessor   *cqrs.EventProcessor
	outbox           *pubsub.Outbox
	publishers       []message.Publisher
	subscribers      []message.Subscriber
}

func NewPubSub(config *settings.PubSub, deps *Dependencies, logger *slog.Logger) (*PubSub, error) {
	uuid.SetGenerator(deps.Generator)
	email.SetValidator(deps.Validator)

	var (
		errs    error
		wlogger = watermill.NewSlogLogger(logger)
	)

	var (
		rPublisher  = redis.MustPublisher(deps.Broker, wlogger)
		rSubscriber = redis.NewSubscriber(deps.Broker, wlogger)
		pPublisher  = postgres.NewPublisher(deps.Database, wlogger)
		pSubscriber = postgres.MustSubscriber(deps.Database, wlogger)
		pForwarder  = postgres.NewForwarder(pPublisher, config.Outbox.Topic)
	)

	var (
		eventBusFactory          = pubsub.MustEventBus(config.Events, wlogger)
		commandBus               = pubsub.MustCommandBus(config.Commands, rPublisher, wlogger)
		registerEventProcessor   = pubsub.MustEventProcessor(config.Events, rSubscriber, wlogger)
		registerCommandProcessor = pubsub.MustCommandProcessor(config.Commands, rSubscriber, wlogger)
		addSplitter              = pubsub.MustSplitter(config.Events, rPublisher, rSubscriber)
		addForwarder             = pubsub.MustForwarder(config.Outbox, rPublisher, pSubscriber, wlogger)
		outbox                   = pubsub.NewOutbox(pForwarder, eventBusFactory)
		router                   = pubsub.NewRouter(wlogger)
	)

	addSplitter(router)

	errs = errors.Join(errs, addForwarder(router))

	eventProcessor, err := registerEventProcessor(router)
	errs = errors.Join(errs, err)

	commandProcessor, err := registerCommandProcessor(router)
	errs = errors.Join(errs, err)

	eventBus, err := eventBusFactory(rPublisher)

	errs = errors.Join(errs, err)
	if errs != nil {
		return nil, ex.Unexpected(errs)
	}

	return &PubSub{
		config:           config,
		deps:             deps,
		router:           router,
		commandBus:       commandBus,
		commandProcessor: commandProcessor,
		eventBus:         eventBus,
		eventProcessor:   eventProcessor,
		outbox:           outbox,
		publishers:       []message.Publisher{rPublisher},
		subscribers:      []message.Subscriber{pSubscriber},
	}, nil
}

func MustPubSub(config *settings.PubSub, deps *Dependencies, logger *slog.Logger) *PubSub {
	ps, err := NewPubSub(config, deps, logger)
	if err != nil {
		panic(err)
	}

	return ps
}

func (p *PubSub) Run(ctx context.Context) error {
	err := p.router.Run(ctx)

	return ex.Unexpected(err)
}

func (p *PubSub) Stop(_ context.Context) {
	var err error

	for _, publisher := range p.publishers {
		err = errors.Join(err, publisher.Close())
	}

	for _, subscriber := range p.subscribers {
		err = errors.Join(err, subscriber.Close())
	}

	err = errors.Join(err, p.router.Close())
	ex.Skip(err)
}
