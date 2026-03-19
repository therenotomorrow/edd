package schema

import (
	"context"

	wsql "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub/postgres"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/ex"
)

const (
	errUnexpectedSubscriber ex.Error = "unexpected subscriber type"
)

func InitSchema(_ context.Context, db sql.Database, topic string) error {
	sub, err := postgres.NewSubscriber(db, nil)
	if err != nil {
		return ex.Unexpected(err)
	}

	defer func() { _ = sub.Close() }()

	ss, ok := sub.(*wsql.Subscriber)
	if !ok {
		return errUnexpectedSubscriber
	}

	err = ss.SubscribeInitialize(topic)

	return ex.Unexpected(err)
}
