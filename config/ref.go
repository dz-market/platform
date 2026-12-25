package config

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

type Ref[T any] struct {
	state *refState[T]
}

type refState[T any] struct {
	raw       any
	resolvers map[string]Resolver

	current atomic.Pointer[T]

	mu       sync.Mutex
	inflight *refreshCall
}

type refreshCall struct {
	done chan struct{}
	err  error
}

func (r *Ref[T]) Get() (T, bool) {
	var zero T

	if r == nil || r.state == nil {
		return zero, false
	}

	value := r.state.current.Load()
	if value == nil {
		return zero, false
	}

	return *value, true
}

func (r *Ref[T]) Ready() bool {
	return r != nil && r.state != nil && r.state.current.Load() != nil
}

func (r *Ref[T]) Refresh(ctx context.Context) error {
	if r == nil || r.state == nil {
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

	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()

		s.inflight = nil

		close(call.done)
	}()

	call.err = s.refresh(ctx)

	return call.err
}

func (r *Ref[T]) init(raw any, resolvers map[string]Resolver) {
	r.state = &refState[T]{
		raw:       raw,
		resolvers: resolvers,
	}
}

func (s *refState[T]) refresh(ctx context.Context) error {
	e := newExpander(s.resolvers)

	expanded := e.node(ctx, s.raw)

	if err := e.err(); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	value, err := decode[T](expanded)
	if err != nil {
		return err
	}

	if err := validateResolved(value); err != nil {
		return fmt.Errorf("%w: %w", ErrValidation, err)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	s.current.Store(&value)

	return nil
}

func (c *refreshCall) wait(ctx context.Context) error {
	select {
	case <-c.done:
		return c.err

	case <-ctx.Done():
		return ctx.Err()
	}
}
