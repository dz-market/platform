package health

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDependency_Check(t *testing.T) {
	t.Run(
		"success", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					dep := dependency{
						opts: DependencyOptions{
							Timeout: time.Second,
						},
						ping: func(context.Context) error {
							return nil
						},
					}

					err := dep.check(t.Context())

					require.NoError(t, err)
				},
			)
		},
	)

	t.Run(
		"ping error", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					errPing := errors.New("ping error")

					dep := dependency{
						opts: DependencyOptions{
							Timeout: time.Second,
						},
						ping: func(context.Context) error {
							return errPing
						},
					}

					err := dep.check(t.Context())

					require.ErrorIs(t, err, errPing)
				},
			)
		},
	)

	t.Run(
		"context canceled before check", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					cancel()

					dep := dependency{
						opts: DependencyOptions{
							Timeout: time.Second,
						},
						ping: func(context.Context) error {
							t.Fatal("ping must not be called")

							return nil
						},
					}

					err := dep.check(ctx)

					require.ErrorIs(t, err, context.Canceled)
				},
			)
		},
	)

	t.Run(
		"timeout during check", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					dep := dependency{
						opts: DependencyOptions{
							Timeout: time.Second,
						},
						ping: func(ctx context.Context) error {
							<-ctx.Done()

							return nil
						},
					}

					err := dep.check(t.Context())

					require.ErrorIs(t, err, context.DeadlineExceeded)
				},
			)
		},
	)
}

func TestDependency_RecordResult(t *testing.T) {
	errPing := errors.New("ping error")

	opts := DependencyOptions{
		FailureThreshold:  3,
		RecoveryThreshold: 2,
	}

	tests := []struct {
		name string
		give dependency
		err  error
		want dependency
	}{
		{
			name: "first success",
			give: dependency{
				opts: opts,
			},
			want: dependency{
				opts:        opts,
				initialized: true,
				successes:   1,
				status: DependencyStatus{
					Ready: true,
				},
			},
		},
		{
			name: "failure threshold reached",
			give: dependency{
				opts:        opts,
				initialized: true,
				failures:    2,
				status: DependencyStatus{
					Ready:     true,
					LastError: errPing,
				},
			},
			err: errPing,
			want: dependency{
				opts:        opts,
				initialized: true,
				failures:    3,
				status: DependencyStatus{
					LastError: errPing,
				},
			},
		},
		{
			name: "recovery threshold reached",
			give: dependency{
				opts:        opts,
				initialized: true,
				successes:   1,
			},
			want: dependency{
				opts:        opts,
				initialized: true,
				successes:   2,
				status: DependencyStatus{
					Ready: true,
				},
			},
		},
		{
			name: "failure below threshold",
			give: dependency{
				opts:        opts,
				initialized: true,
				failures:    1,
				status: DependencyStatus{
					Ready:     true,
					LastError: errPing,
				},
			},
			err: errPing,
			want: dependency{
				opts:        opts,
				initialized: true,
				failures:    2,
				status: DependencyStatus{
					Ready:     true,
					LastError: errPing,
				},
			},
		},
		{
			name: "success resets consecutive failures",
			give: dependency{
				opts:        opts,
				initialized: true,
				failures:    2,
				status: DependencyStatus{
					Ready:     true,
					LastError: errPing,
				},
			},
			want: dependency{
				opts:        opts,
				initialized: true,
				successes:   1,
				status: DependencyStatus{
					Ready: true,
				},
			},
		},
		{
			name: "failure resets consecutive successes",
			give: dependency{
				opts:        opts,
				initialized: true,
				successes:   1,
			},
			err: errPing,
			want: dependency{
				opts:        opts,
				initialized: true,
				failures:    1,
				status: DependencyStatus{
					LastError: errPing,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				dep := tt.give

				dep.recordResult(tt.err)

				require.Equal(t, tt.want, dep)
			},
		)
	}
}

func TestDependency_MarkUnavailable(t *testing.T) {
	errUnavailable := errors.New("dependency unavailable")

	dep := dependency{
		initialized: true,
		successes:   3,
		status: DependencyStatus{
			Ready: true,
		},
	}

	dep.markUnavailable(errUnavailable)

	require.Equal(
		t, dependency{
			initialized: true,
			invalidated: true,
			status: DependencyStatus{
				LastError: errUnavailable,
			},
		}, dep,
	)
}
