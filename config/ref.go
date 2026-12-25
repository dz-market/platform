package config

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type deferredReference interface {
	init(raw any, resolvers map[string]Resolver)
	initialized() bool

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

type refState[T any] struct {
	raw       any
	resolvers map[string]Resolver

	current atomic.Pointer[T]

	mu           sync.Mutex
	inflight     *refreshCall
	lastLoadedAt time.Time
	lastError    error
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

	call := &refreshCall{
		done: make(chan struct{}),
		err:  errRefreshInterrupted,
	}

	s.inflight = call
	s.mu.Unlock()

	var value *T

	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()

		if call.err == nil {
			s.current.Store(value)
			s.lastLoadedAt = time.Now()
		}

		s.lastError = call.err
		s.inflight = nil

		close(call.done)
	}()

	value, call.err = s.load(ctx)

	return call.err
}

func (r *Ref[T]) Status() Status {
	if !r.initialized() {
		return Status{}
	}

	s := r.state

	s.mu.Lock()
	defer s.mu.Unlock()

	return Status{
		Ready:        s.current.Load() != nil,
		Refreshing:   s.inflight != nil,
		LastLoadedAt: s.lastLoadedAt,
		LastError:    s.lastError,
	}
}

func (r *Ref[T]) init(raw any, resolvers map[string]Resolver) {
	r.state = &refState[T]{
		raw:       raw,
		resolvers: resolvers,
	}
}

func (r *Ref[T]) initialized() bool {
	return r != nil && r.state != nil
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

func (c *refreshCall) wait(ctx context.Context) error {
	select {
	case <-c.done:
		return c.err

	case <-ctx.Done():
		return ctx.Err()
	}
}
