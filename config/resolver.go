package config

import (
	"context"
	"errors"
	"time"
)

type Resolver interface {
	Resolve(ctx context.Context, ref string) (any, error)
}

type GroupedResolver interface {
	ResolveGroup(ctx context.Context, refs []string) (map[string]ResolveResult, error)
}

type ResolveResult struct {
	Value any
	Err   error
}

type ReferenceValidator interface {
	ValidateReference(ref string) error
}

type ResolverFunc func(ctx context.Context, ref string) (any, error)

type ResolverOption func(*resolverOptions)

type resolverOptions struct {
	retry              RetryFunc
	refreshInterval    time.Duration
	minRefreshInterval time.Duration
}

type registeredResolver struct {
	resolver Resolver
	opts     resolverOptions
}

func (f ResolverFunc) Resolve(ctx context.Context, ref string) (any, error) {
	return f(ctx, ref)
}

func WithRetry(fn RetryFunc) ResolverOption {
	return func(opts *resolverOptions) {
		opts.retry = fn
	}
}

func WithRefreshInterval(interval time.Duration) ResolverOption {
	return func(opts *resolverOptions) {
		opts.refreshInterval = interval
	}
}

func WithMinRefreshInterval(interval time.Duration) ResolverOption {
	return func(opts *resolverOptions) {
		opts.minRefreshInterval = interval
	}
}

func (o resolverOptions) validate() error {
	if o.refreshInterval < 0 {
		return errors.New("refresh interval must not be negative")
	}

	if o.minRefreshInterval < 0 {
		return errors.New("min refresh interval must not be negative")
	}

	return nil
}
