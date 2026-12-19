package retry

import (
	"errors"
	"time"
)

const (
	defaultInitialBackoff = 500 * time.Millisecond
	defaultMaxBackoff     = 5 * time.Second
	defaultMultiplier     = 2
)

type Options struct {
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	Timeout        time.Duration
	Multiplier     float64
	Jitter         float64
	Retryable      func(error) bool
}

func (o *Options) setDefaults() {
	if o.InitialBackoff == 0 {
		o.InitialBackoff = defaultInitialBackoff
	}

	if o.MaxBackoff == 0 {
		o.MaxBackoff = defaultMaxBackoff
	}

	if o.Multiplier == 0 {
		o.Multiplier = defaultMultiplier
	}
}

func (o *Options) validate() error {
	if o.InitialBackoff < 0 {
		return errors.New("initial backoff must not be negative")
	}

	if o.MaxBackoff < 0 {
		return errors.New("max backoff must not be negative")
	}

	if o.MaxBackoff < o.InitialBackoff {
		return errors.New("max backoff must be greater than or equal to initial backoff")
	}

	if o.Timeout <= 0 {
		return errors.New("timeout is required and must be positive")
	}

	if o.Multiplier < 1 {
		return errors.New("multiplier must be greater than or equal to 1")
	}

	if o.Jitter < 0 || o.Jitter > 1 {
		return errors.New("jitter must be between 0 and 1")
	}

	if o.Retryable == nil {
		return errors.New("retryable function is required")
	}

	return nil
}
