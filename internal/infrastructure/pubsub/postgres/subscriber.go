package postgres

import (
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wsql "github.com/ThreeDotsLabs/watermill-sql/v3/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/sql"
	"github.com/therenotomorrow/ex"
)

const (
	defaultPollInterval = 100 * time.Millisecond
)

func NewSubscriber(driver sql.Database, logger watermill.LoggerAdapter) (message.Subscriber, error) {
	config := wsql.SubscriberConfig{
		ConsumerGroup:  "",
		AckDeadline:    nil,
		PollInterval:   defaultPollInterval,
		ResendInterval: 0,
		RetryInterval:  0,
		BackoffManager: nil,
		SchemaAdapter: wsql.DefaultPostgreSQLSchema{
			GenerateMessagesTableName: nil,
			GeneratePayloadType:       nil,
			SubscribeBatchSize:        0,
		},
		OffsetsAdapter: wsql.DefaultPostgreSQLOffsetsAdapter{
			GenerateMessagesOffsetsTableName: nil,
		},
		InitializeSchema: false,
	}

	sub, err := wsql.NewSubscriber(driver, config, logger)

	return sub, ex.Unexpected(err)
}

func MustSubscriber(driver sql.Database, logger watermill.LoggerAdapter) message.Subscriber {
	sub, err := NewSubscriber(driver, logger)
	if err != nil {
		panic(err)
	}

	return sub
}
