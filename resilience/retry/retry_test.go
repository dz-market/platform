package retry_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dz-market/platform/resilience/retry"
)

func TestDo_Success(t *testing.T) {
	var attempts int

	opts := retry.Options{
		Timeout: 5 * time.Second,
		Retryable: func(error) bool {
			t.Fatal("retryable should not be called")

			return false
		},
	}

	got, err := retry.Do(
		t.Context(), opts, func(context.Context) (string, error) {
			attempts++

			return "success", nil
		},
	)

	require.NoError(t, err)
	require.Equal(t, "success", got)
	require.Equal(t, 1, attempts)
}

func TestDo_RetryableError(t *testing.T) {
	synctest.Test(
		t, func(t *testing.T) {
			temporaryErr := errors.New("temporary error")

			var attempts []time.Duration

			opts := retry.Options{
				InitialBackoff: 500 * time.Millisecond,
				MaxBackoff:     2 * time.Second,
				Timeout:        10 * time.Second,
				Multiplier:     2,
				Retryable: func(err error) bool {
					return errors.Is(err, temporaryErr)
				},
			}

			start := time.Now()

			got, err := retry.Do(
				t.Context(), opts, func(context.Context) (string, error) {
					attempts = append(attempts, time.Since(start))

					if len(attempts) < 5 {
						return "", temporaryErr
					}

					return "success", nil
				},
			)

			require.NoError(t, err)
			require.Equal(t, "success", got)
			require.Equal(
				t, []time.Duration{
					0,
					500 * time.Millisecond,
					1500 * time.Millisecond,
					3500 * time.Millisecond,
					5500 * time.Millisecond,
				}, attempts,
			)
		},
	)
}

func TestDo_PermanentError(t *testing.T) {
	tests := []struct {
		name      string
		retries   int
		wantCalls int
	}{
		{
			name:      "immediate",
			wantCalls: 1,
		},
		{
			name:      "after retries",
			retries:   2,
			wantCalls: 3,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				synctest.Test(
					t, func(t *testing.T) {
						temporaryErr := errors.New("temporary error")
						permanentErr := errors.New("permanent error")

						var attempts int

						opts := retry.Options{
							Timeout: 10 * time.Second,
							Retryable: func(err error) bool {
								return errors.Is(err, temporaryErr)
							},
						}

						got, err := retry.Do(
							t.Context(), opts, func(context.Context) (string, error) {
								attempts++

								if attempts <= tt.retries {
									return "", temporaryErr
								}

								return "", permanentErr
							},
						)

						require.ErrorIs(t, err, permanentErr)
						require.Empty(t, got)
						require.Equal(t, tt.wantCalls, attempts)
					},
				)
			},
		)
	}
}

func TestDo_Timeout(t *testing.T) {
	synctest.Test(
		t, func(t *testing.T) {
			firstErr := errors.New("first error")
			secondErr := errors.New("second error")
			lastErr := errors.New("last error")

			var attempts int

			opts := retry.Options{
				InitialBackoff: time.Second,
				MaxBackoff:     5 * time.Second,
				Timeout:        5 * time.Second,
				Multiplier:     2,
				Retryable:      func(error) bool { return true },
			}

			start := time.Now()

			got, err := retry.Do(
				t.Context(), opts, func(context.Context) (string, error) {
					attempts++

					switch attempts {
					case 1:
						return "", firstErr
					case 2:
						return "", secondErr
					default:
						return "", lastErr
					}
				},
			)

			require.ErrorIs(t, err, retry.ErrTimeout)
			require.ErrorIs(t, err, lastErr)
			require.NotErrorIs(t, err, firstErr)
			require.NotErrorIs(t, err, secondErr)
			require.Empty(t, got)
			require.Equal(t, 3, attempts)
			require.Equal(t, opts.Timeout, time.Since(start))
		},
	)
}

func TestDo_TimeoutDuringOperation(t *testing.T) {
	temporaryErr := errors.New("temporary error")

	tests := []struct {
		name      string
		firstErr  error
		wantErr   error
		wantCalls int
	}{
		{
			name:      "first attempt",
			wantErr:   context.DeadlineExceeded,
			wantCalls: 1,
		},
		{
			name:      "after retryable error",
			firstErr:  temporaryErr,
			wantErr:   temporaryErr,
			wantCalls: 2,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				synctest.Test(
					t, func(t *testing.T) {
						var attempts int

						opts := retry.Options{
							Timeout:   5 * time.Second,
							Retryable: func(error) bool { return true },
						}

						start := time.Now()

						got, err := retry.Do(
							t.Context(), opts, func(ctx context.Context) (string, error) {
								attempts++

								if attempts == 1 && tt.firstErr != nil {
									return "", tt.firstErr
								}

								<-ctx.Done()

								return "", ctx.Err()
							},
						)

						require.ErrorIs(t, err, retry.ErrTimeout)
						require.ErrorIs(t, err, tt.wantErr)
						require.Empty(t, got)
						require.Equal(t, tt.wantCalls, attempts)
						require.Equal(t, opts.Timeout, time.Since(start))
					},
				)
			},
		)
	}
}

func TestDo_ContextCancellation(t *testing.T) {
	opts := retry.Options{
		InitialBackoff: 5 * time.Second,
		Timeout:        10 * time.Second,
		Retryable:      func(error) bool { return true },
	}

	t.Run(
		"before operation", func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			_, err := retry.Do(
				ctx, opts, func(context.Context) (string, error) {
					t.Fatal("operation should not be called")

					return "", nil
				},
			)

			require.ErrorIs(t, err, context.Canceled)
		},
	)

	t.Run(
		"during operation", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()

					_, err := retry.Do(
						ctx, opts, func(ctx context.Context) (string, error) {
							cancel()

							return "", ctx.Err()
						},
					)

					require.ErrorIs(t, err, context.Canceled)
				},
			)
		},
	)

	t.Run(
		"during backoff", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()

					var err error

					go func() {
						_, err = retry.Do(
							ctx, opts, func(context.Context) (string, error) {
								return "", errors.New("temporary error")
							},
						)
					}()

					synctest.Wait()

					cancel()

					synctest.Wait()

					require.ErrorIs(t, err, context.Canceled)
				},
			)
		},
	)
}

func TestDo_ParentDeadlineExceeded(t *testing.T) {
	synctest.Test(
		t, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			opts := retry.Options{
				Timeout:   5 * time.Second,
				Retryable: func(error) bool { return true },
			}

			_, err := retry.Do(
				ctx, opts, func(ctx context.Context) (string, error) {
					<-ctx.Done()

					return "", ctx.Err()
				},
			)

			require.ErrorIs(t, err, context.DeadlineExceeded)
			require.NotErrorIs(t, err, retry.ErrTimeout)
		},
	)
}

func TestDo_InvalidOptions(t *testing.T) {
	var opts retry.Options

	got, err := retry.Do(
		t.Context(), opts, func(context.Context) (string, error) {
			t.Fatal("operation should not be called")

			return "", nil
		},
	)

	require.Error(t, err)
	require.Empty(t, got)
}

func TestDo_NilOperation(t *testing.T) {
	opts := retry.Options{
		Timeout:   5 * time.Second,
		Retryable: func(error) bool { return true },
	}

	got, err := retry.Do[string](t.Context(), opts, nil)

	require.Error(t, err)
	require.Empty(t, got)
}
