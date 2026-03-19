package watermill

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
)

type Forwarder func(router *message.Router) error

func NewForwarder(
	config pubsub.OutboxTopicsConfig,
	pub message.Publisher,
	sub message.Subscriber,
	logger watermill.LoggerAdapter,
) (Forwarder, error) {
	err := config.Validate()
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	fConfig := forwarder.Config{
		ForwarderTopic:      config.Topic,
		Middlewares:         []message.HandlerMiddleware{ForwardLogMiddleware},
		CloseTimeout:        0,
		AckWhenCannotUnwrap: false,
		Router:              nil,
	}

	return func(router *message.Router) error {
		fConfig := fConfig
		fConfig.Router = router

		_, err = forwarder.NewForwarder(sub, pub, logger, fConfig)
		if err != nil {
			return pubsub.ErrInvalidConfig.Because(err)
		}

		return nil
	}, nil
}

func MustForwarder(
	config pubsub.OutboxTopicsConfig,
	pub message.Publisher,
	sub message.Subscriber,
	logger watermill.LoggerAdapter,
) Forwarder {
	frw, err := NewForwarder(config, pub, sub, logger)
	if err != nil {
		panic(err)
	}

	return frw
}
