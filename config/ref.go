package config

import (
	"sync"
	"sync/atomic"
)

type Ref[T any] struct {
	state *refState[T]
}

type refState[T any] struct {
	raw       any
	resolvers map[string]Resolver

	mu      sync.Mutex
	current atomic.Pointer[T]
}

func (r *Ref[T]) Get() (T, bool) {
	var zero T

	if r.state == nil {
		return zero, false
	}

	value := r.state.current.Load()
	if value == nil {
		return zero, false
	}

	return *value, true
}

func (r *Ref[T]) Ready() bool {
	return r.state != nil && r.state.current.Load() != nil
}

func (r *Ref[T]) init(raw any, resolvers map[string]Resolver) {
	r.state = &refState[T]{
		raw:       raw,
		resolvers: resolvers,
	}
}
