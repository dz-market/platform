package config

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"regexp"

	"github.com/goccy/go-yaml"
)

const (
	defaultConfigPath = "configs/config.yml"
	defaultEnvPath    = ".env"
)

var schemePattern = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

type Option func(*loader)

type loader struct {
	configPath string
	envPath    string
	resolvers  map[string]registeredResolver
	onResolve  ResolutionCallback
	err        error
}

func WithPath(path string) Option {
	return func(l *loader) {
		l.configPath = path
	}
}

func WithEnvPath(envPath string) Option {
	return func(l *loader) {
		l.envPath = envPath
	}
}

func WithEnv(env Env) Option {
	return WithResolver(schemeEnv, env)
}

func WithResolver(scheme string, r Resolver, opts ...ResolverOption) Option {
	var options resolverOptions

	for _, opt := range opts {
		opt(&options)
	}

	if options.retry != nil {
		r = retryResolver{
			resolver: r,
			retry:    options.retry,
		}
	}

	return func(l *loader) {
		if !schemePattern.MatchString(scheme) {
			l.err = fmt.Errorf("resolver scheme %q: must match %s", scheme, schemePattern)

			return
		}

		if err := options.validate(); err != nil {
			l.err = fmt.Errorf("resolver %q: %w", scheme, err)

			return
		}

		l.resolvers[scheme] = registeredResolver{
			resolver: r,
			opts:     options,
		}
	}
}

func WithResolutionCallback(fn ResolutionCallback) Option {
	return func(l *loader) {
		l.onResolve = fn
	}
}

func Load[T any](ctx context.Context, opts ...Option) (cfg T, err error) {
	cfg, err = load[T](ctx, opts...)
	if err != nil {
		return cfg, err
	}

	if err := validate(cfg); err != nil {
		return cfg, fmt.Errorf("%w: %w", ErrValidation, err)
	}

	return cfg, nil
}

func LoadWithManager[T any](ctx context.Context, options Options, opts ...Option) (T, *Manager, error) {
	var zero T

	manager, err := newManager(options)
	if err != nil {
		return zero, nil, err
	}

	cfg, err := Load[T](ctx, opts...)
	if err != nil {
		return zero, nil, err
	}

	manager.discover(reflect.ValueOf(&cfg))

	return cfg, manager, nil
}

func load[T any](ctx context.Context, opts ...Option) (cfg T, err error) {
	l := loader{
		configPath: defaultConfigPath,
		envPath:    defaultEnvPath,
		resolvers:  make(map[string]registeredResolver),
	}

	for _, opt := range opts {
		opt(&l)
	}

	if l.err != nil {
		return cfg, l.err
	}

	if _, ok := l.resolvers[schemeEnv]; !ok {
		env, err := LoadEnv(l.envPath)
		if err != nil {
			return cfg, fmt.Errorf("load env: %w", err)
		}

		l.resolvers[schemeEnv] = registeredResolver{
			resolver: env,
		}
	}

	raw, err := os.ReadFile(l.configPath)
	if err != nil {
		return cfg, fmt.Errorf("%w: %w", ErrReadFile, err)
	}

	var tree map[string]any
	if err := yaml.Unmarshal(raw, &tree); err != nil {
		return cfg, fmt.Errorf("%w: %w", ErrParseYAML, err)
	}

	e := newExpander(l.resolvers)

	prepared, err := e.prepare(tree, reflect.TypeFor[T](), "", "", l.onResolve)
	if err != nil {
		return cfg, err
	}

	expanded := e.node(ctx, prepared)

	if err := e.err(); err != nil {
		return cfg, err
	}

	return decode[T](expanded)
}
