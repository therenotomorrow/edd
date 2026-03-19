package watermill

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/pkg/conv"
)

func NewCommandBus(
	config pubsub.CommandsTopicsConfig,
	pub message.Publisher,
	logger watermill.LoggerAdapter,
) (*cqrs.CommandBus, error) {
	err := config.Validate()
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	cbConfig := cqrs.CommandBusConfig{
		GeneratePublishTopic: func(params cqrs.CommandBusGeneratePublishTopicParams) (string, error) {
			return pubsub.NewTopicName(config.Topic, params.CommandName), nil
		},
		OnSend:    nil,
		Marshaler: conv.JSONMarshaler,
		Logger:    logger,
	}

	bus, err := cqrs.NewCommandBusWithConfig(pub, cbConfig)
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	return bus, nil
}

func MustCommandBus(
	config pubsub.CommandsTopicsConfig,
	pub message.Publisher,
	logger watermill.LoggerAdapter,
) *cqrs.CommandBus {
	bus, err := NewCommandBus(config, pub, logger)
	if err != nil {
		panic(err)
	}

	return bus
}

type CommandProcessor func(router *message.Router) (*cqrs.CommandProcessor, error)

func NewCommandProcessor(
	config pubsub.CommandsTopicsConfig,
	subscriber pubsub.Subscriber,
	logger watermill.LoggerAdapter,
) (CommandProcessor, error) {
	err := config.Validate()
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	cpConfig := cqrs.CommandProcessorConfig{
		GenerateSubscribeTopic: func(params cqrs.CommandProcessorGenerateSubscribeTopicParams) (string, error) {
			return pubsub.NewTopicName(config.Topic, params.CommandName), nil
		},
		SubscriberConstructor: func(params cqrs.CommandProcessorSubscriberConstructorParams) (message.Subscriber, error) {
			return subscriber(pubsub.NewConsumerGroup(config.Topic, params.HandlerName))
		},
		OnHandle:                 nil,
		AckCommandHandlingErrors: false,
		Marshaler:                conv.JSONMarshaler,
		Logger:                   logger,
	}

	return func(router *message.Router) (*cqrs.CommandProcessor, error) {
		processor, err := cqrs.NewCommandProcessorWithConfig(router, cpConfig)
		if err != nil {
			return nil, pubsub.ErrInvalidConfig.Because(err)
		}

		return processor, nil
	}, nil
}

func MustCommandProcessor(
	config pubsub.CommandsTopicsConfig,
	subscriber pubsub.Subscriber,
	logger watermill.LoggerAdapter,
) CommandProcessor {
	processor, err := NewCommandProcessor(config, subscriber, logger)
	if err != nil {
		panic(err)
	}

	return processor
}
