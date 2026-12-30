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
		entry, err := e.resolver(ref)
		if err != nil {
			return nil, err
		}

		res.value, res.err = entry.resolver.Resolve(ctx, ref.target)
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

func (e *expander) resolver(ref reference) (registeredResolver, error) {
	entry, ok := e.resolvers[ref.scheme]
	if !ok {
		return registeredResolver{}, fmt.Errorf("%w: %s: unknown scheme %q", ErrInvalidReference, ref.raw, ref.scheme)
	}

	return entry, nil
}

func (e *expander) inspectReference(ref reference, policy *refreshPolicy) error {
	entry, err := e.resolver(ref)
	if err != nil {
		return err
	}

	policy.merge(entry.opts)

	validator, ok := entry.resolver.(ReferenceValidator)
	if !ok {
		return nil
	}

	if err := validator.ValidateReference(ref.target); err != nil {
		return fmt.Errorf("%s: %w", ref.raw, err)
	}

	return nil
}

func (e *expander) inspectReferences(node any, policy *refreshPolicy) error {
	switch v := node.(type) {
	case string:
		return e.inspectString(v, policy)

	case map[string]any:
		for key, child := range v {
			if err := e.inspectReferences(child, policy); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		}

	case []any:
		for i, child := range v {
			if err := e.inspectReferences(child, policy); err != nil {
				return fmt.Errorf("[%d]: %w", i, err)
			}
		}
	}

	return nil
}

func (e *expander) inspectString(text string, policy *refreshPolicy) error {
	for _, match := range refPattern.FindAllString(text, -1) {
		if match == "$$" {
			continue
		}

		ref, err := parseReference(match)
		if err != nil {
			return err
		}

		if err := e.inspectReference(ref, policy); err != nil {
			return err
		}
	}

	return nil
}
