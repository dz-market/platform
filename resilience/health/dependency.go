package health

import (
	"context"
)

type DependencyStatus struct {
	Ready     bool
	LastError error
}

type dependency struct {
	opts DependencyOptions
	ping func(context.Context) error

	initialized bool
	invalidated bool
	failures    int
	successes   int
	status      DependencyStatus
}

func (d *dependency) check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, d.opts.Timeout)
	defer cancel()

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := d.ping(ctx); err != nil {
		return err
	}

	return ctx.Err()
}

func (d *dependency) recordResult(err error) {
	if err != nil {
		d.failures++
		d.successes = 0
		d.status.LastError = err

		if d.failures >= d.opts.FailureThreshold {
			d.status.Ready = false
		}

		return
	}

	d.successes++
	d.failures = 0
	d.status.LastError = nil

	if !d.initialized || d.successes >= d.opts.RecoveryThreshold {
		d.initialized = true
		d.status.Ready = true
	}
}

func (d *dependency) markUnavailable(err error) {
	d.invalidated = true
	d.status.Ready = false
	d.status.LastError = err
	d.failures = 0
	d.successes = 0
}
