package config

import "context"

var (
	_ Resolver           = retryResolver{}
	_ GroupedResolver    = retryGroupedResolver{}
	_ ReferenceValidator = retryResolver{}
)

type RetryFunc func(ctx context.Context, operation func(context.Context) error) error

type retryResolver struct {
	resolver Resolver
	retry    RetryFunc
}

type retryGroupedResolver struct {
	retryResolver
	grouped GroupedResolver
}

func (r retryResolver) Resolve(ctx context.Context, ref string) (any, error) {
	var value any

	err := r.retry(
		ctx, func(ctx context.Context) error {
			var err error

			value, err = r.resolver.Resolve(ctx, ref)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (r retryGroupedResolver) ResolveGroup(ctx context.Context, refs []string) (map[string]ResolveResult, error) {
	var results map[string]ResolveResult

	err := r.retry(
		ctx, func(ctx context.Context) error {
			var err error

			results, err = r.grouped.ResolveGroup(ctx, refs)

			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r retryResolver) ValidateReference(ref string) error {
	validator, ok := r.resolver.(ReferenceValidator)
	if !ok {
		return nil
	}

	return validator.ValidateReference(ref)
}

func withRetry(r Resolver, retry RetryFunc) Resolver {
	base := retryResolver{
		resolver: r,
		retry:    retry,
	}

	if grouped, ok := r.(GroupedResolver); ok {
		return retryGroupedResolver{
			retryResolver: base,
			grouped:       grouped,
		}
	}

	return base
}
