package trace

import (
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/ex"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type Publisher struct {
	message.Publisher
}

func (t Publisher) Publish(topic string, msgs ...*message.Message) error {
	for _, msg := range msgs {
		otel.GetTextMapPropagator().Inject(msg.Context(), propagation.MapCarrier(msg.Metadata))
	}

	err := t.Publisher.Publish(topic, msgs...)

	return ex.Unexpected(err)
}
