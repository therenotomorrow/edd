package watermill

import (
	"time"

	clog "github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/lithammer/shortuuid/v3"
)

const (
	defaultMaxRetries      = 10
	defaultInitialInterval = time.Millisecond * 100
	defaultMultiplier      = 2
)

func RetryMiddleware(logger watermill.LoggerAdapter) message.HandlerMiddleware {
	retry := middleware.Retry{
		MaxRetries:          defaultMaxRetries,
		InitialInterval:     defaultInitialInterval,
		MaxInterval:         time.Second,
		Multiplier:          defaultMultiplier,
		MaxElapsedTime:      0,
		RandomizationFactor: 0,
		OnRetryHook:         nil,
		ShouldRetry:         nil,
		ResetContextOnRetry: false,
		Logger:              logger,
	}

	return retry.Middleware
}

func CorrelationIDMiddleware(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := msg.Context()
		log := clog.FromContext(ctx)

		reqCorrelationID := msg.Metadata.Get("correlation_id")
		if reqCorrelationID == "" {
			reqCorrelationID = shortuuid.New()
		}

		ctx = clog.ToContext(ctx, log.With("correlation_id", reqCorrelationID))
		ctx = clog.ContextWithCorrelationID(ctx, reqCorrelationID)

		msg.SetContext(ctx)

		return next(msg)
	}
}

func LoggingMiddleware(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := msg.Context()
		hdl := message.HandlerNameFromCtx(ctx)
		log := clog.FromContext(ctx).With(
			"message", msg.UUID,
			"payload", string(msg.Payload),
			"metadata", msg.Metadata,
			"handler", hdl,
		)

		log.Info("new message")

		msgs, err := next(msg)
		if err != nil {
			log.Error("cannot handle message", "error", err)
		}

		return msgs, err
	}
}

func ForwardLogMiddleware(next message.HandlerFunc) message.HandlerFunc {
	return func(msg *message.Message) ([]*message.Message, error) {
		ctx := msg.Context()
		log := clog.FromContext(ctx)

		log.Info("forward message",
			"message", msg.UUID,
			"payload", string(msg.Payload),
			"metadata", msg.Metadata,
		)

		return next(msg)
	}
}
