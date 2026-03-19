package datalake

import (
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/internal/messages"
	"github.com/therenotomorrow/edd/internal/models/read"
	"github.com/therenotomorrow/edd/internal/services"
	"github.com/therenotomorrow/edd/internal/services/datalake/adapters"
	"github.com/therenotomorrow/edd/internal/services/datalake/ports"
	"github.com/therenotomorrow/edd/pkg/conv"
)

type DataLake struct {
	storage    ports.Storage
	subscriber pubsub.Subscriber
	topic      string
}

func New(
	topic string,
	db sql.Database,
	subscriber pubsub.Subscriber,
) *DataLake {
	return &DataLake{
		topic:      topic,
		subscriber: subscriber,
		storage:    adapters.NewStorage(db),
	}
}

type eventData struct {
	Header messages.Header `json:"header"`
}

func (l *DataLake) TrackEvent(msg *message.Message) error {
	ctx := msg.Context()
	log := services.LogFromContext(ctx, "datalake", "TrackEvent")

	var event eventData

	err := conv.JSONMarshaler.Unmarshal(msg, &event)
	if err != nil {
		log.Error("failed to unmarshal event", "error", err)

		return messages.ErrHandleMessage.Because(err)
	}

	eventName := conv.JSONMarshaler.NameFromMessage(msg)
	if eventName == "" {
		log.Error("failed to unmarshal event", "error", err)

		return messages.ErrMissingMessageName
	}

	err = l.storage.InsertEvent(ctx, &read.Event{
		ID:          event.Header.ID.String(),
		PublishedAt: event.Header.PublishedAt,
		Name:        eventName,
		Payload:     msg.Payload,
	})
	if err != nil {
		log.Error("cannot insert event", "error", err)

		return messages.ErrHandleMessage.Because(err)
	}

	return nil
}

func (l *DataLake) Register(router *message.Router) error {
	sub, err := l.subscriber(pubsub.NewConsumerGroup(l.topic, "datalake"))
	if err != nil {
		return err
	}

	_ = router.AddConsumerHandler("DataLake", l.topic, sub, l.TrackEvent)

	return nil
}
