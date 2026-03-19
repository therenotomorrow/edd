package watermill

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages/events"
	"github.com/therenotomorrow/edd/pkg/conv"
)

type EventBus func(pub message.Publisher) (*cqrs.EventBus, error)

func NewEventBus(config pubsub.EventsTopicsConfig, logger watermill.LoggerAdapter) (EventBus, error) {
	err := config.Validate()
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	ebConfig := cqrs.EventBusConfig{
		GeneratePublishTopic: func(params cqrs.GenerateEventPublishTopicParams) (string, error) {
			event, ok := params.Event.(events.Event)
			if !ok {
				return "", events.ErrInvalidEventType
			}

			topic := config.Topic
			if event.IsInternal() {
				topic = pubsub.NewTopicName(config.Internal, params.EventName)
			}

			return topic, nil
		},
		OnPublish: nil,
		Marshaler: conv.JSONMarshaler,
		Logger:    logger,
	}

	return func(pub message.Publisher) (*cqrs.EventBus, error) {
		bus, err := cqrs.NewEventBusWithConfig(pub, ebConfig)
		if err != nil {
			return nil, pubsub.ErrInvalidConfig.Because(err)
		}

		return bus, nil
	}, nil
}

func MustEventBus(config pubsub.EventsTopicsConfig, logger watermill.LoggerAdapter) EventBus {
	bus, err := NewEventBus(config, logger)
	if err != nil {
		panic(err)
	}

	return bus
}

type EventProcessor func(router *message.Router) (*cqrs.EventProcessor, error)

func NewEventProcessor(
	config pubsub.EventsTopicsConfig,
	subscriber pubsub.Subscriber,
	logger watermill.LoggerAdapter,
) (EventProcessor, error) {
	err := config.Validate()
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	epConfig := cqrs.EventProcessorConfig{
		GenerateSubscribeTopic: func(params cqrs.EventProcessorGenerateSubscribeTopicParams) (string, error) {
			event, ok := params.EventHandler.NewEvent().(events.Event)
			if !ok {
				return "", events.ErrInvalidEventType
			}

			prefix := config.Topic
			if event.IsInternal() {
				prefix = config.Internal
			}

			return pubsub.NewTopicName(prefix, params.EventName), nil
		},
		SubscriberConstructor: func(params cqrs.EventProcessorSubscriberConstructorParams) (message.Subscriber, error) {
			return subscriber(pubsub.NewConsumerGroup(config.Topic, params.HandlerName))
		},
		OnHandle:          nil,
		AckOnUnknownEvent: false,
		Marshaler:         conv.JSONMarshaler,
		Logger:            logger,
	}

	return func(router *message.Router) (*cqrs.EventProcessor, error) {
		processor, err := cqrs.NewEventProcessorWithConfig(router, epConfig)
		if err != nil {
			return nil, pubsub.ErrInvalidConfig.Because(err)
		}

		return processor, nil
	}, nil
}

func MustEventProcessor(
	config pubsub.EventsTopicsConfig,
	subscriber pubsub.Subscriber,
	logger watermill.LoggerAdapter,
) EventProcessor {
	processor, err := NewEventProcessor(config, subscriber, logger)
	if err != nil {
		panic(err)
	}

	return processor
}
