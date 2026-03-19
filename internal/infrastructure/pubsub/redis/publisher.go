package redis

import (
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/broker"
	"github.com/therenotomorrow/edd/pkg/trace"
	"github.com/therenotomorrow/ex"
)

func NewPublisher(driver broker.Broker, logger watermill.LoggerAdapter) (message.Publisher, error) {
	config := redisstream.PublisherConfig{
		Client:        driver,
		Marshaller:    nil,
		Maxlens:       nil,
		DefaultMaxlen: 0,
	}

	var pub message.Publisher

	pub, err := redisstream.NewPublisher(config, logger)
	if err != nil {
		return nil, ex.Unexpected(err)
	}

	pub = trace.Publisher{Publisher: pub}
	pub = log.CorrelationPublisherDecorator{Publisher: pub}

	return pub, nil
}

func MustPublisher(driver broker.Broker, logger watermill.LoggerAdapter) message.Publisher {
	pub, err := NewPublisher(driver, logger)
	if err != nil {
		panic(err)
	}

	return pub
}
