package idempotent

import (
	"context"
	"net/http"
)

const (
	idempotencyHeader = "Idempotency-Key"
)

func FromRequest(r *http.Request) (context.Context, error) {
	ctx := r.Context()

	idk := r.Header.Get(idempotencyHeader)
	if idk == "" {
		return ctx, ErrMissingIdempotencyKey
	}

	return ToContext(ctx, idk), nil
}
