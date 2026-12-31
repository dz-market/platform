package config

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type deferredReference interface {
	init(raw any, resolvers map[string]registeredResolver, path string, policy refreshPolicy, onResolve ResolutionCallback)
	initialized() bool
	refreshInterval() time.Duration
	refresh(ctx context.Context, manual bool) error

	Ready() bool
	Refresh(ctx context.Context) error
}

type Ref[T any] struct {
	state *refState[T]
}

type Status struct {
	Ready        bool
	Refreshing   bool
	LastLoadedAt time.Time
	LastError    error
}

type ResolutionCallback func(ctx context.Context, path string, status Status)

type refState[T any] struct {
	raw       any
	resolvers map[string]registeredResolver
	path      string
	policy    refreshPolicy
	onResolve ResolutionCallback

	current atomic.Pointer[T]

	mu                  sync.Mutex
	inflight            *refreshCall
	lastLoadedAt        time.Time
	lastManualAttemptAt time.Time
	lastError           error
}

type refreshPolicy struct {
	interval          time.Duration
	minManualInterval time.Duration
}

type refreshCall struct {
	done chan struct{}
	err  error
}

func (r *Ref[T]) Get() (T, bool) {
	var zero T

	if !r.initialized() {
		return zero, false
	}

	value := r.state.current.Load()
	if value == nil {
		return zero, false
	}

	return *value, true
}

func (r *Ref[T]) Ready() bool {
	return r.initialized() && r.state.current.Load() != nil
}

func (r *Ref[T]) Refresh(ctx context.Context) error {
	return r.refresh(ctx, true)
}

func (r *Ref[T]) Status() Status {
	if !r.initialized() {
		return Status{}
	}

	s := r.state

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.statusLocked()
}

func (r *Ref[T]) init(raw any, resolvers map[string]registeredResolver, path string, policy refreshPolicy, onResolve ResolutionCallback) {
	r.state = &refState[T]{
		raw:       raw,
		resolvers: resolvers,
		path:      path,
		policy:    policy,
		onResolve: onResolve,
	}
}

func (r *Ref[T]) initialized() bool {
	return r != nil && r.state != nil
}

func (r *Ref[T]) refreshInterval() time.Duration {
	return r.state.policy.interval
}

//revive:disable-next-line:flag-parameter // Only manual refreshes are subject to rate limiting.
func (r *Ref[T]) refresh(ctx context.Context, manual bool) error {
	if !r.initialized() {
		return ErrUninitializedReference
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	s := r.state

	s.mu.Lock()

	if call := s.inflight; call != nil {
		s.mu.Unlock()

		return call.wait(ctx)
	}

	if manual {
		now := time.Now()

		if !s.lastManualAttemptAt.IsZero() && now.Sub(s.lastManualAttemptAt) < s.policy.minManualInterval {
			s.mu.Unlock()

			return ErrRefreshRateLimited
		}

		s.lastManualAttemptAt = now
	}

	call := &refreshCall{
		done: make(chan struct{}),
		err:  errRefreshInterrupted,
	}

	s.inflight = call
	s.mu.Unlock()

	var value *T

	defer func() {
		status := s.complete(call, value)

		if s.onResolve != nil {
			s.onResolve(ctx, s.path, status)
		}
	}()

	value, call.err = s.load(ctx)

	return call.err
}

func (s *refState[T]) load(ctx context.Context) (*T, error) {
	e := newExpander(s.resolvers)

	expanded := e.node(ctx, s.raw)

	if err := e.err(); err != nil {
		return nil, err
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	value, err := decode[T](expanded)
	if err != nil {
		return nil, err
	}

	if err := validateResolved(value); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrValidation, err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return &value, nil
}

func (s *refState[T]) complete(call *refreshCall, value *T) Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	if call.err == nil {
		s.current.Store(value)
		s.lastLoadedAt = time.Now()
	}

	s.lastError = call.err
	s.inflight = nil

	close(call.done)

	return s.statusLocked()
}

func (s *refState[T]) statusLocked() Status {
	return Status{
		Ready:        s.current.Load() != nil,
		Refreshing:   s.inflight != nil,
		LastLoadedAt: s.lastLoadedAt,
		LastError:    s.lastError,
	}
}

func (c *refreshCall) wait(ctx context.Context) error {
	select {
	case <-c.done:
		return c.err

	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *refreshPolicy) merge(opts resolverOptions) {
	if opts.refreshInterval > 0 && (p.interval == 0 || opts.refreshInterval < p.interval) {
		p.interval = opts.refreshInterval
	}

	p.minManualInterval = max(p.minManualInterval, opts.minRefreshInterval)
}
