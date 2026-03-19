package idempotent

import (
	"context"

	"github.com/google/uuid"
	"github.com/therenotomorrow/ex"
)

type ctxKey int

const (
	idempotencyKey ctxKey = iota
)

const (
	ErrMissingIdempotencyKey ex.Error = "missing idempotency key"
	ErrCorruptedContext      ex.Error = "corrupted idempotency context"
)

func NewContext(ctx context.Context) context.Context {
	if _, ok := ctx.Value(idempotencyKey).(string); ok {
		return ctx
	}

	return context.WithValue(ctx, idempotencyKey, uuid.NewString())
}

func ToContext(ctx context.Context, idk string) context.Context {
	if idk == "" {
		ex.Panic(ErrCorruptedContext)
	}

	return context.WithValue(ctx, idempotencyKey, idk)
}

func FromContext(ctx context.Context) string {
	idk, ok := ctx.Value(idempotencyKey).(string)
	if !ok {
		ex.Panic(ErrCorruptedContext)
	}

	return idk
}
