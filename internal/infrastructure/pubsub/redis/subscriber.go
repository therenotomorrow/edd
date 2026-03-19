package redis

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/therenotomorrow/edd/internal/infrastructure/broker"
	"github.com/therenotomorrow/edd/internal/infrastructure/pubsub"
	"github.com/therenotomorrow/ex"
)

func NewSubscriber(driver broker.Broker, logger watermill.LoggerAdapter) pubsub.Subscriber {
	config := redisstream.SubscriberConfig{
		Client:                        driver,
		Unmarshaller:                  nil,
		Consumer:                      "",
		ConsumerGroup:                 "",
		NackResendSleep:               0,
		BlockTime:                     0,
		ClaimInterval:                 0,
		ClaimBatchSize:                0,
		MaxIdleTime:                   0,
		CheckConsumersInterval:        0,
		ConsumerTimeout:               0,
		OldestId:                      "",
		FanOutOldestId:                "",
		ShouldClaimPendingMessage:     nil,
		ShouldStopOnReadErrors:        nil,
		DisableIndefiniteInitialBlock: false,
	}

	return func(consumerGroup string) (message.Subscriber, error) {
		config := config
		config.ConsumerGroup = consumerGroup

		sub, err := redisstream.NewSubscriber(config, logger)

		return sub, ex.Unexpected(err)
	}
}
