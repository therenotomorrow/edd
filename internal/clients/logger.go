package clients

import (
	"context"
	"log/slog"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
)

func LogFromContext(ctx context.Context, service, method string) *slog.Logger {
	return log.FromContext(ctx).With("service", service, "method", method)
}
