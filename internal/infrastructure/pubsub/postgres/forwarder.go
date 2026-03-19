package postgres

import (
	"context"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill/components/forwarder"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/pkg/trace"
	"github.com/therenotomorrow/ex"
)

func NewForwarder(publisher pubsub.Publisher, topic string) pubsub.Forwarder {
	return func(ctx context.Context) (message.Publisher, error) {
		pub, err := publisher(ctx)
		if err != nil {
			return nil, ex.Unexpected(err)
		}

		pub = forwarder.NewPublisher(pub, forwarder.PublisherConfig{ForwarderTopic: topic})
		pub = trace.Publisher{Publisher: pub}
		pub = log.CorrelationPublisherDecorator{Publisher: pub}

		return pub, nil
	}
}
