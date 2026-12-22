package health_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dz-market/platform/resilience/health"
)

const testPeriod = 5 * time.Second

func TestChecker_Register(t *testing.T) {
	ping := func(context.Context) error {
		return nil
	}

	t.Run(
		"success", func(t *testing.T) {
			checker := newChecker(t)

			err := checker.Register("dep", health.DependencyOptions{}, ping)

			require.NoError(t, err)
		},
	)

	t.Run(
		"empty name", func(t *testing.T) {
			checker := newChecker(t)

			err := checker.Register("", health.DependencyOptions{}, ping)

			require.Error(t, err)
		},
	)

	t.Run(
		"nil ping", func(t *testing.T) {
			checker := newChecker(t)

			err := checker.Register("dep", health.DependencyOptions{}, nil)

			require.Error(t, err)
		},
	)

	t.Run(
		"duplicate dependency", func(t *testing.T) {
			checker := newChecker(t)

			require.NoError(t, checker.Register("dep", health.DependencyOptions{}, ping))

			err := checker.Register("dep", health.DependencyOptions{}, ping)

			require.Error(t, err)
		},
	)

	t.Run(
		"register after run", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					startChecker(t, checker)

					err := checker.Register("dep", health.DependencyOptions{}, ping)

					require.Error(t, err)
				},
			)
		},
	)

	t.Run(
		"register after shutdown", func(t *testing.T) {
			checker := newChecker(t)
			require.NoError(t, checker.Shutdown(t.Context()))

			err := checker.Register("dep", health.DependencyOptions{}, ping)

			require.Error(t, err)
		},
	)
}

func TestChecker_Run(t *testing.T) {
	t.Run(
		"already running", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					startChecker(t, checker)

					err := checker.Run(t.Context())

					require.Error(t, err)
				},
			)
		},
	)

	t.Run(
		"run after shutdown", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					startChecker(t, checker)

					require.NoError(t, checker.Shutdown(t.Context()))

					err := checker.Run(t.Context())

					require.Error(t, err)
				},
			)
		},
	)

	t.Run(
		"context canceled", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)

					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()

					done := make(chan error, 1)

					go func() {
						done <- checker.Run(ctx)
					}()

					synctest.Wait()
					require.Empty(t, done)

					cancel()

					require.NoError(t, <-done)
				},
			)
		},
	)
}

func TestChecker_Shutdown(t *testing.T) {
	t.Run(
		"shutdown before run", func(t *testing.T) {
			checker := newChecker(t)

			err := checker.Shutdown(t.Context())

			require.NoError(t, err)
			require.False(t, checker.Ready())
		},
	)

	t.Run(
		"repeated shutdown", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					startChecker(t, checker)

					require.NoError(t, checker.Shutdown(t.Context()))

					err := checker.Shutdown(t.Context())

					require.NoError(t, err)
				},
			)
		},
	)

	t.Run(
		"shutdown during check", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					release := make(chan struct{})

					require.NoError(
						t, checker.Register(
							"dep", health.DependencyOptions{},
							func(context.Context) error {
								<-release

								return nil
							},
						),
					)

					startChecker(t, checker)

					done := make(chan error, 1)

					go func() {
						done <- checker.Shutdown(t.Context())
					}()

					synctest.Wait()
					require.Empty(t, done)

					close(release)

					require.NoError(t, <-done)
					require.False(t, checker.Ready())
				},
			)
		},
	)

	t.Run(
		"shutdown timeout", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					release := make(chan struct{})

					defer close(release)

					require.NoError(
						t, checker.Register(
							"dep", health.DependencyOptions{},
							func(context.Context) error {
								<-release

								return nil
							},
						),
					)

					startChecker(t, checker)

					ctx, cancel := context.WithTimeout(t.Context(), time.Second)
					defer cancel()

					err := checker.Shutdown(ctx)

					require.ErrorIs(t, err, context.DeadlineExceeded)
				},
			)
		},
	)
}

func TestChecker_ReadinessTransitions(t *testing.T) {
	t.Run(
		"before run", func(t *testing.T) {
			checker := newChecker(t)

			require.False(t, checker.Ready())
		},
	)

	t.Run(
		"no dependencies", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					startChecker(t, checker)

					require.True(t, checker.Ready())
				},
			)
		},
	)

	t.Run(
		"initial check pending", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					release := make(chan struct{})

					defer close(release)

					require.NoError(
						t, checker.Register(
							"dep", health.DependencyOptions{}, func(context.Context) error {
								<-release

								return nil
							},
						),
					)

					startChecker(t, checker)

					require.False(t, checker.Ready())
				},
			)
		},
	)

	t.Run(
		"dependency failure and recovery", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					errPing := errors.New("ping error")

					var unavailable atomic.Bool

					require.NoError(
						t, checker.Register(
							"dep-1", health.DependencyOptions{}, func(context.Context) error {
								return nil
							},
						),
					)

					require.NoError(
						t, checker.Register(
							"dep-2", health.DependencyOptions{}, func(context.Context) error {
								if unavailable.Load() {
									return errPing
								}

								return nil
							},
						),
					)

					startChecker(t, checker)

					require.True(t, checker.Ready())

					unavailable.Store(true)
					synctest.Sleep(testPeriod)

					require.False(t, checker.Ready())

					status, ok := checker.Status("dep-1")
					require.True(t, ok)
					require.True(t, status.Ready)
					require.NoError(t, status.LastError)

					status, ok = checker.Status("dep-2")
					require.True(t, ok)
					require.False(t, status.Ready)
					require.ErrorIs(t, status.LastError, errPing)

					unavailable.Store(false)
					synctest.Sleep(testPeriod)

					require.True(t, checker.Ready())

					status, ok = checker.Status("dep-2")
					require.True(t, ok)
					require.True(t, status.Ready)
					require.NoError(t, status.LastError)
				},
			)
		},
	)
}

func TestChecker_ReadinessNotifications(t *testing.T) {
	t.Run(
		"readiness changes", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					var changes []bool

					checker, err := health.New(
						health.Options{
							Period:  testPeriod,
							Timeout: time.Second,
							OnReadyChange: func(ready bool) {
								changes = append(changes, ready)
							},
						},
					)
					require.NoError(t, err)

					require.NoError(
						t, checker.Register(
							"dep", health.DependencyOptions{},
							func(context.Context) error {
								return nil
							},
						),
					)

					startChecker(t, checker)

					synctest.Sleep(testPeriod)

					require.NoError(t, checker.MarkUnavailable("dep", errors.New("unavailable")))

					synctest.Sleep(testPeriod)

					require.NoError(t, checker.Shutdown(t.Context()))
					require.Equal(t, []bool{true, false, true, false}, changes)
				},
			)
		},
	)

	t.Run(
		"pending notifications", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					var changes []bool

					release := make(chan struct{})

					checker, err := health.New(
						health.Options{
							Period:  testPeriod,
							Timeout: time.Second,
							OnReadyChange: func(ready bool) {
								<-release

								changes = append(changes, ready)
							},
						},
					)
					require.NoError(t, err)

					require.NoError(
						t, checker.Register(
							"dep", health.DependencyOptions{},
							func(context.Context) error {
								return nil
							},
						),
					)

					startChecker(t, checker)

					require.NoError(t, checker.MarkUnavailable("dep", errors.New("unavailable")))
					synctest.Sleep(testPeriod)

					require.True(t, checker.Ready())
					require.Empty(t, changes)

					done := make(chan error, 1)

					go func() {
						done <- checker.Shutdown(t.Context())
					}()

					synctest.Wait()
					require.Empty(t, done)

					close(release)

					require.NoError(t, <-done)
					require.Equal(t, []bool{true, false, true, false}, changes)
				},
			)
		},
	)
}

func TestChecker_Status(t *testing.T) {
	t.Run(
		"unknown dependency", func(t *testing.T) {
			checker := newChecker(t)

			status, ok := checker.Status("unknown")

			require.False(t, ok)
			require.Equal(t, health.DependencyStatus{}, status)
		},
	)
}

func TestChecker_MarkUnavailable(t *testing.T) {
	errUnavailable := errors.New("dependency unavailable")

	t.Run(
		"unknown dependency", func(t *testing.T) {
			checker := newChecker(t)

			err := checker.MarkUnavailable("unknown", errUnavailable)

			require.Error(t, err)
		},
	)

	t.Run(
		"immediate unavailability", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)

					require.NoError(
						t, checker.Register(
							"dep", health.DependencyOptions{
								FailureThreshold:  3,
								RecoveryThreshold: 2,
							},
							func(context.Context) error {
								return nil
							},
						),
					)

					startChecker(t, checker)
					require.True(t, checker.Ready())

					err := checker.MarkUnavailable("dep", errUnavailable)

					require.NoError(t, err)
					require.False(t, checker.Ready())

					status, ok := checker.Status("dep")
					require.True(t, ok)
					require.False(t, status.Ready)
					require.ErrorIs(t, status.LastError, errUnavailable)

					synctest.Sleep(testPeriod)
					require.False(t, checker.Ready())

					synctest.Sleep(testPeriod)
					require.True(t, checker.Ready())
				},
			)
		},
	)

	t.Run(
		"ignore stale check result", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					checker := newChecker(t)
					release := make(chan struct{})

					require.NoError(
						t, checker.Register(
							"dep", health.DependencyOptions{}, func(context.Context) error {
								<-release

								return nil
							},
						),
					)

					startChecker(t, checker)

					err := checker.MarkUnavailable("dep", errUnavailable)

					close(release)
					synctest.Wait()

					require.NoError(t, err)
					require.False(t, checker.Ready())

					status, ok := checker.Status("dep")
					require.True(t, ok)
					require.False(t, status.Ready)
					require.ErrorIs(t, status.LastError, errUnavailable)

					synctest.Sleep(testPeriod)
					require.True(t, checker.Ready())
				},
			)
		},
	)
}

func newChecker(t *testing.T) *health.Checker {
	t.Helper()

	checker, err := health.New(
		health.Options{
			Period:  testPeriod,
			Timeout: time.Second,
		},
	)
	require.NoError(t, err)

	return checker
}

func startChecker(t *testing.T, checker *health.Checker) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)

	go func() {
		done <- checker.Run(ctx)
	}()

	t.Cleanup(
		func() {
			cancel()
			synctest.Wait()

			shutdownCtx, shutdownCancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
			defer shutdownCancel()

			require.NoError(t, checker.Shutdown(shutdownCtx))
			require.NoError(t, <-done)
		},
	)

	synctest.Wait()
}
