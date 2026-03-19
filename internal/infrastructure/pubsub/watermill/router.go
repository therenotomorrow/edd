package watermill

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/therenotomorrow/edd/internal/infrastructure/metrics"
	"github.com/therenotomorrow/edd/pkg/trace"
)

func NewRouter(logger watermill.LoggerAdapter) *message.Router {
	router := message.NewDefaultRouter(logger)
	router.AddMiddleware(
		middleware.Recoverer,
		RetryMiddleware(logger),
		CorrelationIDMiddleware,
		LoggingMiddleware,
		metrics.Middleware,
		trace.Middleware,
	)

	return router
}
