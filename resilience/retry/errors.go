package retry

import (
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("retry timeout")

func timeoutError(timeout time.Duration, lastErr error) error {
	if lastErr == nil {
		return fmt.Errorf("%w after %s", ErrTimeout, timeout)
	}

	return fmt.Errorf("%w after %s: last operation error: %w", ErrTimeout, timeout, lastErr)
}
