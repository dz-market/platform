package config

import (
	"context"
	"errors"
	"fmt"
)

type result struct {
	value any
	err   error
}

func (e *expander) resolve(ctx context.Context, ref reference) (any, error) {
	key := ref.key()

	res, ok := e.cache[key]
	if !ok {
		resolver, ok := e.resolvers[ref.scheme]
		if !ok {
			return nil, fmt.Errorf("%w: %s: unknown scheme %q", ErrInvalidReference, ref.raw, ref.scheme)
		}

		res.value, res.err = resolver.Resolve(ctx, ref.target)
		e.cache[key] = res
	}

	switch {
	case res.err == nil:
		return res.value, nil

	case errors.Is(res.err, ErrNotFound) && ref.hasFallback:
		return ref.fallback, nil

	case errors.Is(res.err, ErrNotFound):
		return nil, fmt.Errorf("%w: %s", ErrMissingReference, ref.raw)

	case errors.Is(res.err, ErrInvalidReference),
		errors.Is(res.err, ErrInvalidValue):
		return nil, fmt.Errorf("%s: %w", ref.raw, res.err)

	default:
		return nil, fmt.Errorf("%w: %s: %w", ErrResolverFailed, ref.raw, res.err)
	}
}
