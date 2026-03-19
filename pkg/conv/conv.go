package conv

import (
	"github.com/google/uuid"
	domuuid "github.com/therenotomorrow/edd/internal/domain/uuid"
)

func Map[T, R any](collection []T, transform func(item T) R) []R {
	result := make([]R, len(collection))

	for idx, item := range collection {
		result[idx] = transform(item)
	}

	return result
}

func MapErr[T, R any](collection []T, transform func(item T) (R, error)) ([]R, error) {
	result := make([]R, len(collection))

	for idx, item := range collection {
		r, err := transform(item)
		if err != nil {
			return nil, err
		}

		result[idx] = r
	}

	return result, nil
}

func NilIfZero[T comparable](val T) *T {
	var zero T
	if val == zero {
		return nil
	}

	return &val
}

func ZeroIfNil[T comparable](val *T) T {
	var zero T
	if val == nil {
		return zero
	}

	return *val
}

func UUIDFromGoogle(g uuid.UUID) domuuid.UUID {
	return domuuid.Conv(g.String())
}

func UUIDToGoogle(d domuuid.UUID) uuid.UUID {
	return uuid.MustParse(d.Value())
}
