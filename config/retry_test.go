package config

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func retryOnce(ctx context.Context, operation func(context.Context) error) error {
	if err := operation(ctx); err != nil {
		return operation(ctx)
	}

	return nil
}

func TestRetryResolver_Resolve(t *testing.T) {
	t.Parallel()

	t.Run(
		"failure", func(t *testing.T) {
			t.Parallel()

			wantErr := errors.New("failure")

			var calls int

			resolver := retryResolver{
				resolver: ResolverFunc(
					func(context.Context, string) (any, error) {
						calls++

						return nil, wantErr
					},
				),
				retry: retryOnce,
			}

			got, err := resolver.Resolve(t.Context(), "key")

			require.ErrorIs(t, err, wantErr)
			require.Nil(t, got)
			require.Equal(t, 2, calls)
		},
	)

	t.Run(
		"context propagation", func(t *testing.T) {
			t.Parallel()

			resolver := retryResolver{
				resolver: ResolverFunc(
					func(ctx context.Context, _ string) (any, error) {
						return nil, ctx.Err()
					},
				),
				retry: func(ctx context.Context, operation func(context.Context) error) error {
					ctx, cancel := context.WithCancel(ctx)
					cancel()

					return operation(ctx)
				},
			}

			_, err := resolver.Resolve(t.Context(), "key")

			require.ErrorIs(t, err, context.Canceled)
		},
	)
}

func TestRetryResolver_ValidateReference(t *testing.T) {
	t.Parallel()

	t.Run(
		"with validator", func(t *testing.T) {
			t.Parallel()

			var called bool

			resolver := retryResolver{
				resolver: Env(noLookup),
				retry: func(context.Context, func(context.Context) error) error {
					called = true

					return nil
				},
			}

			err := resolver.ValidateReference("")

			require.ErrorIs(t, err, ErrInvalidReference)
			require.False(t, called)
		},
	)

	t.Run(
		"without validator", func(t *testing.T) {
			t.Parallel()

			resolver := retryResolver{
				resolver: ResolverFunc(
					func(context.Context, string) (any, error) {
						return "value", nil
					},
				),
				retry: retryOnce,
			}

			err := resolver.ValidateReference("key")

			require.NoError(t, err)
		},
	)
}
