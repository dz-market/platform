package config

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewManager(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{name: "zero startup timeout"},
		{
			name: "positive startup timeout",
			opts: Options{
				StartupTimeout: time.Second,
			},
		},
		{
			name: "negative startup timeout",
			opts: Options{
				StartupTimeout: -time.Second,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				manager, err := newManager(tt.opts)

				if tt.wantErr {
					require.Error(t, err)
					require.Nil(t, manager)

					return
				}

				require.NoError(t, err)
				require.NotNil(t, manager)
				require.Equal(t, tt.opts, manager.opts)
				require.Equal(t, stateCreated, manager.state)
				require.NotNil(t, manager.done)
			},
		)
	}
}

func TestManager_Run(t *testing.T) {
	t.Parallel()

	t.Run(
		"success", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					release := make(chan struct{})
					paths := make(chan string, 2)

					lookup := lookupFrom(
						map[string]string{
							"VALUE":  "value",
							"TEXT":   "text",
							"NUMBER": "1",
						},
					)

					env := func(name string) (string, bool) {
						if name == "VALUE" {
							<-release
						}

						return lookup(name)
					}

					cfg, manager, err := LoadWithManager[testDeferredConfig](
						t.Context(),
						Options{},
						testdataFile("deferred.yml"),
						WithResolver(
							schemeEnv,
							Env(env),
							WithMinRefreshInterval(10*time.Second),
						),
						WithResolutionCallback(
							func(_ context.Context, path string, _ Status) {
								paths <- path
							},
						),
					)
					require.NoError(t, err)

					runErr := runManager(t.Context(), manager)

					require.True(t, cfg.Nested.Item.Ready())
					require.False(t, cfg.Value.Ready())

					require.False(t, manager.Ready())
					require.ErrorIs(t, manager.Check(t.Context()), ErrReferencesNotReady)

					require.Len(t, paths, 1)
					require.Equal(t, "nested.item", <-paths)

					close(release)

					synctest.Wait()

					require.True(t, cfg.Value.Ready())
					require.True(t, manager.Ready())
					require.NoError(t, manager.Check(t.Context()))

					require.Len(t, paths, 1)
					require.Equal(t, "value", <-paths)

					got, ok := cfg.Value.Get()
					require.True(t, ok)
					require.Equal(t, "value", got)

					err = cfg.Value.Refresh(t.Context())
					require.NoError(t, err)

					err = manager.Shutdown(t.Context())
					require.NoError(t, err)

					require.NoError(t, <-runErr)
				},
			)
		},
	)

	t.Run(
		"already running", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					manager, err := newManager(Options{})
					require.NoError(t, err)

					runErr := runManager(t.Context(), manager)

					err = manager.Run(t.Context())
					require.Error(t, err)

					err = manager.Shutdown(t.Context())
					require.NoError(t, err)

					require.NoError(t, <-runErr)
				},
			)
		},
	)

	t.Run(
		"context canceled", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					manager, err := newManager(Options{})
					require.NoError(t, err)

					ctx, cancel := context.WithCancel(t.Context())

					runErr := runManager(ctx, manager)

					require.True(t, manager.Ready())

					cancel()

					require.NoError(t, <-runErr)
					require.False(t, manager.Ready())
				},
			)
		},
	)
}

func TestManager_RunInitializationErrors(t *testing.T) {
	t.Parallel()

	resolverErr := errors.New("resolver failed")

	tests := []struct {
		name     string
		opts     Options
		resolver Resolver
		wantErr  error
	}{
		{
			name: "initialization failure",
			resolver: ResolverFunc(
				func(context.Context, string) (any, error) {
					return nil, resolverErr
				},
			),
			wantErr: resolverErr,
		},
		{
			name: "startup timeout",
			opts: Options{
				StartupTimeout: 5 * time.Second,
			},
			resolver: ResolverFunc(
				func(ctx context.Context, _ string) (any, error) {
					<-ctx.Done()

					return nil, ctx.Err()
				},
			),
			wantErr: context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				synctest.Test(
					t, func(t *testing.T) {
						manager, _ := newManagerWithResolver(t, tt.opts, tt.resolver, refreshPolicy{})

						start := time.Now()

						err := manager.Run(t.Context())
						require.ErrorIs(t, err, tt.wantErr)
						require.False(t, manager.Ready())

						if tt.opts.StartupTimeout > 0 {
							require.Equal(t, tt.opts.StartupTimeout, time.Since(start))
						}
					},
				)
			},
		)
	}
}

func TestManager_PeriodicRefresh(t *testing.T) {
	t.Parallel()

	t.Run(
		"success", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					const interval = 10 * time.Second

					values := valueSequence("first", "second")

					env := func(_ string) (string, bool) {
						value, ok := <-values

						return value, ok
					}

					manager, ref := newManagerWithResolver(
						t,
						Options{},
						Env(env),
						refreshPolicy{
							interval: interval,
						},
					)

					runErr := runManager(t.Context(), manager)

					assertValue := func(want string) {
						t.Helper()

						got, ok := ref.Get()
						require.True(t, ok)
						require.Equal(t, want, got)
					}

					assertValue("first")

					time.Sleep(interval / 2)
					synctest.Wait()
					assertValue("first")

					time.Sleep(interval / 2)
					synctest.Wait()
					assertValue("second")

					require.NoError(t, manager.Shutdown(t.Context()))
					require.NoError(t, <-runErr)
				},
			)
		},
	)

	t.Run(
		"refresh failure", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					const interval = 10 * time.Second

					resolverErr := errors.New("resolver failed")

					var calls int

					resolver := ResolverFunc(
						func(context.Context, string) (any, error) {
							calls++

							if calls > 1 {
								return nil, resolverErr
							}

							return "value", nil
						},
					)

					manager, _ := newManagerWithResolver(
						t,
						Options{},
						resolver,
						refreshPolicy{
							interval: interval,
						},
					)

					runErr := runManager(t.Context(), manager)

					require.True(t, manager.Ready())

					time.Sleep(interval)
					synctest.Wait()

					require.Len(t, runErr, 1)
					require.ErrorIs(t, <-runErr, resolverErr)
					require.False(t, manager.Ready())
					require.Equal(t, 2, calls)
				},
			)
		},
	)

	t.Run(
		"shutdown stops refreshes", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					const interval = 10 * time.Second

					var calls int

					env := func(_ string) (string, bool) {
						calls++

						return "value", true
					}

					manager, _ := newManagerWithResolver(
						t,
						Options{},
						Env(env),
						refreshPolicy{
							interval: interval,
						},
					)

					runErr := runManager(t.Context(), manager)

					time.Sleep(interval)
					synctest.Wait()

					require.NoError(t, manager.Shutdown(t.Context()))
					require.NoError(t, <-runErr)
					require.Equal(t, 2, calls)

					time.Sleep(interval)
					synctest.Wait()

					require.Equal(t, 2, calls)
				},
			)
		},
	)
}

func TestManager_DifferentRefreshIntervals(t *testing.T) {
	synctest.Test(
		t, func(t *testing.T) {
			const interval = 10 * time.Second

			manager, err := newManager(Options{})
			require.NoError(t, err)

			values := map[string]<-chan string{
				"FIRST":  valueSequence("a", "a1", "a2"),
				"SECOND": valueSequence("b", "b1"),
			}

			env := func(name string) (string, bool) {
				ch, ok := values[name]
				if !ok {
					return "", false
				}

				value, ok := <-ch

				return value, ok
			}

			resolvers := map[string]registeredResolver{
				schemeEnv: {
					resolver: Env(env),
				},
			}

			var first, second Ref[string]

			first.init("${env:FIRST}", resolvers, "first", refreshPolicy{interval: interval}, nil)
			second.init("${env:SECOND}", resolvers, "second", refreshPolicy{interval: 2 * interval}, nil)

			manager.refs = []deferredReference{&first, &second}

			runErr := runManager(t.Context(), manager)

			assertValues := func(wantFirst, wantSecond string) {
				t.Helper()

				got, ok := first.Get()
				require.True(t, ok)
				require.Equal(t, wantFirst, got)

				got, ok = second.Get()
				require.True(t, ok)
				require.Equal(t, wantSecond, got)
			}

			assertValues("a", "b")

			time.Sleep(interval)
			synctest.Wait()
			assertValues("a1", "b")

			time.Sleep(interval)
			synctest.Wait()
			assertValues("a2", "b1")

			require.NoError(t, manager.Shutdown(t.Context()))
			require.NoError(t, <-runErr)
		},
	)
}

func TestManager_DisabledPeriodicRefresh(t *testing.T) {
	synctest.Test(
		t, func(t *testing.T) {
			const interval = 10 * time.Second

			type config struct {
				Value  Ref[string] `config:"refresh=false" yaml:"value"`
				Nested struct {
					Item Ref[testItem] `yaml:"item"`
				} `yaml:"nested"`
			}

			values := valueSequence("first", "second")
			texts := valueSequence("first", "second")

			env := func(name string) (string, bool) {
				switch name {
				case "VALUE":
					value, ok := <-values

					return value, ok

				case "TEXT":
					text, ok := <-texts

					return text, ok

				case "NUMBER":
					return "1", true

				default:
					return "", false
				}
			}

			cfg, manager, err := LoadWithManager[config](
				t.Context(),
				Options{},
				testdataFile("deferred.yml"),
				WithResolver(
					schemeEnv,
					Env(env),
					WithRefreshInterval(interval),
				),
			)
			require.NoError(t, err)

			runErr := runManager(t.Context(), manager)

			time.Sleep(interval)
			synctest.Wait()

			value, ok := cfg.Value.Get()
			require.True(t, ok)
			require.Equal(t, "first", value)

			item, ok := cfg.Nested.Item.Get()
			require.True(t, ok)
			require.Equal(t, "second", item.Text)

			require.NoError(t, cfg.Value.Refresh(t.Context()))

			value, ok = cfg.Value.Get()
			require.True(t, ok)
			require.Equal(t, "second", value)

			require.NoError(t, manager.Shutdown(t.Context()))
			require.NoError(t, <-runErr)
		},
	)
}

func TestManager_Refresh(t *testing.T) {
	t.Parallel()

	newPair := func(t *testing.T, env Env, policy refreshPolicy) (*Manager, *Ref[string], *Ref[string]) {
		t.Helper()

		manager, err := newManager(Options{})
		require.NoError(t, err)

		resolvers := map[string]registeredResolver{
			schemeEnv: {
				resolver: env,
			},
		}

		var first, second Ref[string]

		first.init("${env:FIRST}", resolvers, "first", policy, nil)
		second.init("${env:SECOND}", resolvers, "second", refreshPolicy{}, nil)

		manager.refs = []deferredReference{&first, &second}

		return manager, &first, &second
	}

	assertValue := func(t *testing.T, ref *Ref[string], want string) {
		t.Helper()

		got, ok := ref.Get()
		require.True(t, ok)
		require.Equal(t, want, got)
	}

	t.Run(
		"success", func(t *testing.T) {
			t.Parallel()

			vars := map[string]string{
				"FIRST":  "a",
				"SECOND": "b",
			}

			manager, first, second := newPair(t, lookupFrom(vars), refreshPolicy{})

			err := manager.Refresh(t.Context())
			require.NoError(t, err)

			assertValue(t, first, "a")
			assertValue(t, second, "b")

			vars["FIRST"] = "a1"
			vars["SECOND"] = "b1"

			err = manager.Refresh(t.Context())
			require.NoError(t, err)

			assertValue(t, first, "a1")
			assertValue(t, second, "b1")
		},
	)

	t.Run(
		"partial failure", func(t *testing.T) {
			t.Parallel()

			vars := map[string]string{
				"SECOND": "b",
			}

			manager, first, second := newPair(t, lookupFrom(vars), refreshPolicy{})

			err := manager.Refresh(t.Context())
			require.ErrorIs(t, err, ErrMissingReference)

			require.False(t, first.Ready())
			assertValue(t, second, "b")
		},
	)

	t.Run(
		"rate limited", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					vars := map[string]string{
						"FIRST":  "a",
						"SECOND": "b",
					}

					manager, first, second := newPair(
						t, lookupFrom(vars), refreshPolicy{
							minManualInterval: 10 * time.Second,
						},
					)

					err := manager.Refresh(t.Context())
					require.NoError(t, err)

					vars["FIRST"] = "a1"
					vars["SECOND"] = "b1"

					err = manager.Refresh(t.Context())
					require.ErrorIs(t, err, ErrRefreshRateLimited)

					assertValue(t, first, "a")
					assertValue(t, second, "b1")
				},
			)
		},
	)

	t.Run(
		"context canceled", func(t *testing.T) {
			t.Parallel()

			manager, err := newManager(Options{})
			require.NoError(t, err)

			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			err = manager.Refresh(ctx)
			require.ErrorIs(t, err, context.Canceled)
		},
	)

	t.Run(
		"after shutdown", func(t *testing.T) {
			t.Parallel()

			manager, err := newManager(Options{})
			require.NoError(t, err)

			require.NoError(t, manager.Shutdown(t.Context()))

			err = manager.Refresh(t.Context())
			require.ErrorIs(t, err, ErrManagerStopped)
		},
	)
}

func TestManager_Shutdown(t *testing.T) {
	t.Parallel()

	t.Run(
		"before run", func(t *testing.T) {
			t.Parallel()

			manager, err := newManager(Options{})
			require.NoError(t, err)

			err = manager.Shutdown(t.Context())
			require.NoError(t, err)

			err = manager.Run(t.Context())
			require.Error(t, err)
		},
	)

	t.Run(
		"already stopped", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					manager, err := newManager(Options{})
					require.NoError(t, err)

					runErr := runManager(t.Context(), manager)

					err = manager.Shutdown(t.Context())
					require.NoError(t, err)

					require.NoError(t, <-runErr)

					err = manager.Shutdown(t.Context())
					require.NoError(t, err)
				},
			)
		},
	)

	t.Run(
		"during initialization", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					manager, _ := newManagerWithResolver(
						t,
						Options{},
						ResolverFunc(
							func(ctx context.Context, _ string) (any, error) {
								<-ctx.Done()

								return nil, ctx.Err()
							},
						),
						refreshPolicy{},
					)

					runErr := runManager(t.Context(), manager)
					require.False(t, manager.Ready())

					err := manager.Shutdown(t.Context())
					require.NoError(t, err)

					require.NoError(t, <-runErr)
				},
			)
		},
	)

	t.Run(
		"context deadline exceeded", func(t *testing.T) {
			t.Parallel()

			synctest.Test(
				t, func(t *testing.T) {
					release := make(chan struct{})

					manager, _ := newManagerWithResolver(
						t,
						Options{},
						ResolverFunc(
							func(ctx context.Context, _ string) (any, error) {
								<-release

								return nil, ctx.Err()
							},
						),
						refreshPolicy{},
					)

					runErr := runManager(t.Context(), manager)

					ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
					defer cancel()

					err := manager.Shutdown(ctx)

					close(release)

					require.ErrorIs(t, err, context.DeadlineExceeded)
					require.NoError(t, <-runErr)
				},
			)
		},
	)
}

func newManagerWithResolver(t *testing.T, opts Options, resolver Resolver, policy refreshPolicy) (*Manager, *Ref[string]) {
	t.Helper()

	manager, err := newManager(opts)
	require.NoError(t, err)

	resolvers := map[string]registeredResolver{
		schemeEnv: {
			resolver: resolver,
		},
	}

	var ref Ref[string]

	ref.init("${env:VALUE}", resolvers, "value", policy, nil)

	manager.refs = []deferredReference{&ref}

	return manager, &ref
}

func runManager(ctx context.Context, manager *Manager) <-chan error {
	runErr := make(chan error, 1)

	go func() {
		runErr <- manager.Run(ctx)
	}()

	synctest.Wait()

	return runErr
}

func valueSequence(values ...string) <-chan string {
	ch := make(chan string, len(values))

	for _, value := range values {
		ch <- value
	}

	close(ch)

	return ch
}
