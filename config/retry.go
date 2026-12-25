package config

import "context"

var (
	_ Resolver           = retryResolver{}
	_ ReferenceValidator = retryResolver{}
)

type RetryFunc func(ctx context.Context, operation func(context.Context) error) error

type retryResolver struct {
	resolver Resolver
	retry    RetryFunc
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

func (r retryResolver) ValidateReference(ref string) error {
	validator, ok := r.resolver.(ReferenceValidator)
	if !ok {
		return nil
	}

	return validator.ValidateReference(ref)
}
