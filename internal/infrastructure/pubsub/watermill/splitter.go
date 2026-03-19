package watermill

import (
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/messages/events"
	"github.com/therenotomorrow/edd/pkg/conv"
)

type Splitter func(router *message.Router)

func NewSplitter(
	config pubsub.EventsTopicsConfig,
	pub message.Publisher,
	subscriber pubsub.Subscriber,
) (Splitter, error) {
	err := config.Validate()
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	sub, err := subscriber(pubsub.NewConsumerGroup(config.Topic, "splitter"))
	if err != nil {
		return nil, pubsub.ErrInvalidConfig.Because(err)
	}

	return func(router *message.Router) {
		_ = router.AddConsumerHandler("Splitter", config.Topic, sub, func(msg *message.Message) error {
			eventName := conv.JSONMarshaler.NameFromMessage(msg)
			if eventName == "" {
				return messages.ErrMissingMessageName
			}

			err := pub.Publish(pubsub.NewTopicName(config.Topic, eventName), msg)
			if err != nil {
				return events.ErrPublishEvent.Because(err)
			}

			return nil
		})
	}, nil
}

func MustSplitter(
	config pubsub.EventsTopicsConfig,
	pub message.Publisher,
	subscriber pubsub.Subscriber,
) Splitter {
	slt, err := NewSplitter(config, pub, subscriber)
	if err != nil {
		panic(err)
	}

	return slt
}
