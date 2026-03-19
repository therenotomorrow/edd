package pubsub

import (
	"context"

	"github.com/ThreeDotsLabs/watermill/message"
)

type EventBus interface {
	Publish(ctx context.Context, event any) error
}

type CommandBus interface {
	Send(ctx context.Context, command any) error
}

type Outbox interface {
	Publish(ctx context.Context, event any) error
	Outbox() bool
}

type Forwarder func(ctx context.Context) (message.Publisher, error)

type Publisher func(ctx context.Context) (message.Publisher, error)

type Subscriber func(consumerGroup string) (message.Subscriber, error)

func NewConsumerGroup(prefix, name string) string {
	return "group." + prefix + "." + name
}

func NewTopicName(prefix, topic string) string {
	return prefix + "." + topic
}
