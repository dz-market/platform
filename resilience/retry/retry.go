package retry

import (
	"context"
	"errors"
	"time"
)

func Do[T any](ctx context.Context, opts Options, operation func(context.Context) (T, error)) (T, error) {
	opts.setDefaults()

	var zero T

	if err := opts.validate(); err != nil {
		return zero, err
	}

	if operation == nil {
		return zero, errors.New("operation function is required")
	}

	retryCtx, cancel := context.WithTimeoutCause(ctx, opts.Timeout, ErrTimeout)
	defer cancel()

	var lastErr error

	backoff := opts.InitialBackoff

	for retryCtx.Err() == nil {
		result, err := operation(retryCtx)
		if err == nil {
			return result, nil
		}

		if ctxErr := retryCtx.Err(); ctxErr != nil {
			if lastErr == nil || !errors.Is(err, ctxErr) {
				lastErr = err
			}

			break
		}

		if !opts.Retryable(err) {
			return zero, err
		}

		lastErr = err

		delay := applyJitter(backoff, opts.MaxBackoff, opts.Jitter)

		if err := wait(retryCtx, delay); err != nil {
			break
		}

		backoff = nextBackoff(backoff, opts.MaxBackoff, opts.Multiplier)
	}

	cause := context.Cause(retryCtx)
	if errors.Is(cause, ErrTimeout) {
		return zero, timeoutError(opts.Timeout, lastErr)
	}

	return zero, cause
}

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
