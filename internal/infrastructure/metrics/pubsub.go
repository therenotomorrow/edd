package metrics

import (
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/prometheus/client_golang/prometheus"
)

func Middleware(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := msg.Context()
		labels := prometheus.Labels{
			"topic":   message.SubscribeTopicFromCtx(ctx),
			"handler": message.HandlerNameFromCtx(ctx),
		}

		start := time.Now()

		msgs, err := next(msg)
		if err != nil {
			messagesProcessingFailedTotalCounter.With(labels).Inc()
		}

		finish := time.Since(start)

		messagesProcessedTotalCounter.With(labels).Inc()
		messagesProcessingDurationSecondsSummary.With(labels).Observe(finish.Seconds())

		return msgs, err
	}
}
