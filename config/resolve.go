package config

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
)

func (e *expander) resolve(ctx context.Context, ref reference) (any, error) {
	key := ref.key()

	res, ok := e.cache[key]
	if !ok {
		entry, err := e.resolver(ref)
		if err != nil {
			return nil, err
		}

		res.Value, res.Err = entry.resolver.Resolve(ctx, ref.target)
		e.cache[key] = res
	}

	switch {
	case res.Err == nil:
		return res.Value, nil

	case errors.Is(res.Err, ErrNotFound) && ref.hasFallback:
		return ref.fallback, nil

	case errors.Is(res.Err, ErrNotFound):
		return nil, fmt.Errorf("%w: %s", ErrMissingReference, ref.raw)

	case errors.Is(res.Err, ErrInvalidReference),
		errors.Is(res.Err, ErrInvalidValue):
		return nil, fmt.Errorf("%s: %w", ref.raw, res.Err)

	default:
		return nil, fmt.Errorf("%w: %s: %w", ErrResolverFailed, ref.raw, res.Err)
	}
}

func (e *expander) resolveGroups(ctx context.Context, groups referenceGroups) {
	for scheme, targets := range groups {
		entry, ok := e.resolvers[scheme]
		if !ok {
			continue
		}

		resolver, ok := entry.resolver.(GroupedResolver)
		if !ok {
			continue
		}

		refs := slices.Sorted(maps.Keys(targets))

		results, err := resolver.ResolveGroup(ctx, refs)

		for _, target := range refs {
			ref := reference{
				scheme: scheme,
				target: target,
			}

			if err != nil {
				e.cache[ref.key()] = ResolveResult{Err: err}

				continue
			}

			result, ok := results[target]
			if !ok {
				result.Err = fmt.Errorf("resolver returned no result for %q", target)
			}

			e.cache[ref.key()] = result
		}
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
	return walkReferences(
		node, func(match string) error {
			ref, err := parseReference(match)
			if err != nil {
				return err
			}

			return e.inspectReference(ref, policy)
		},
	)
}

func walkReferences(node any, visit func(match string) error) error {
	switch v := node.(type) {
	case string:
		return walkString(v, visit)

	case map[string]any:
		for key, child := range v {
			if err := walkReferences(child, visit); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		}

	case []any:
		for i, child := range v {
			if err := walkReferences(child, visit); err != nil {
				return fmt.Errorf("[%d]: %w", i, err)
			}
		}
	}

	return nil
}

func walkString(text string, visit func(match string) error) error {
	for _, match := range refPattern.FindAllString(text, -1) {
		if match == "$$" {
			continue
		}

		if err := visit(match); err != nil {
			return err
		}
	}

	return nil
}
