package postgres

import (
	"context"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	wsql "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/edd/pkg/trace"
	"github.com/therenotomorrow/ex"
)

func NewPublisher(driver sql.Database, logger watermill.LoggerAdapter) pubsub.Publisher {
	config := wsql.PublisherConfig{
		SchemaAdapter: wsql.DefaultPostgreSQLSchema{
			GenerateMessagesTableName: nil,
			GeneratePayloadType:       nil,
			SubscribeBatchSize:        0,
		},
		AutoInitializeSchema: false,
	}

	return func(ctx context.Context) (message.Publisher, error) {
		var pub message.Publisher

		conn := driver.Conn(ctx)

		pub, err := wsql.NewPublisher(conn, config, logger)
		if err != nil {
			return nil, ex.Unexpected(err)
		}

		pub = trace.Publisher{Publisher: pub}
		pub = log.CorrelationPublisherDecorator{Publisher: pub}

		return pub, nil
	}
}
