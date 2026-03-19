package services

import (
	"context"
	"log/slog"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
)

func CommandLogFromContext(ctx context.Context, handler string, command any) *slog.Logger {
	return log.FromContext(ctx).With("handler", handler, "command", command)
}

func EventLogFromContext(ctx context.Context, handler string, event any) *slog.Logger {
	return log.FromContext(ctx).With("handler", handler, "event", event)
}

func APILogFromContext(ctx context.Context, handler, usecase string) *slog.Logger {
	return log.FromContext(ctx).With("handler", handler, "usecase", usecase)
}

func LogFromContext(ctx context.Context, service, method string) *slog.Logger {
	return log.FromContext(ctx).With("service", service, "method", method)
}
