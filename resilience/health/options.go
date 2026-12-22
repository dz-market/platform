package health

import (
	"errors"
	"time"
)

const (
	defaultFailureThreshold  = 1
	defaultRecoveryThreshold = 1
)

type Options struct {
	Period            time.Duration
	Timeout           time.Duration
	FailureThreshold  int
	RecoveryThreshold int
	OnReadyChange     func(ready bool)
}

type DependencyOptions struct {
	Timeout           time.Duration
	FailureThreshold  int
	RecoveryThreshold int
}

func (o *Options) setDefaults() {
	if o.FailureThreshold == 0 {
		o.FailureThreshold = defaultFailureThreshold
	}

	if o.RecoveryThreshold == 0 {
		o.RecoveryThreshold = defaultRecoveryThreshold
	}
}

func (o *Options) validate() error {
	switch {
	case o.Period <= 0:
		return errors.New("period must be positive")
	case o.Timeout <= 0:
		return errors.New("timeout must be positive")
	case o.FailureThreshold < 0:
		return errors.New("failure threshold must not be negative")
	case o.RecoveryThreshold < 0:
		return errors.New("recovery threshold must not be negative")
	}

	return nil
}

func (o *DependencyOptions) setDefaults(defaults Options) {
	if o.Timeout == 0 {
		o.Timeout = defaults.Timeout
	}

	if o.FailureThreshold == 0 {
		o.FailureThreshold = defaults.FailureThreshold
	}

	if o.RecoveryThreshold == 0 {
		o.RecoveryThreshold = defaults.RecoveryThreshold
	}
}

func (o *DependencyOptions) validate() error {
	switch {
	case o.Timeout <= 0:
		return errors.New("timeout must be positive")
	case o.FailureThreshold < 0:
		return errors.New("failure threshold must not be negative")
	case o.RecoveryThreshold < 0:
		return errors.New("recovery threshold must not be negative")
	}

	return nil
}
