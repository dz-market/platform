package config

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRef_Refresh(t *testing.T) {
	t.Parallel()

	t.Run(
		"success", func(t *testing.T) {
			t.Parallel()

			vars := map[string]string{
				"TEXT":   "first",
				"NUMBER": "1",
			}

			cfg := loadDeferredConfig(t, WithEnv(lookupFrom(vars)))

			ref := &cfg.Nested.Item

			err := ref.Refresh(t.Context())
			require.NoError(t, err)

			got, ok := ref.Get()
			require.True(t, ok)
			require.Equal(
				t, testItem{
					Text:   "first",
					Number: 1,
				}, got,
			)

			require.True(t, ref.Ready())

			status := ref.Status()

			require.True(t, status.Ready)
			require.False(t, status.Refreshing)
			require.NoError(t, status.LastError)
			require.False(t, status.LastLoadedAt.IsZero())

			vars["TEXT"] = "second"
			vars["NUMBER"] = "2"

			err = ref.Refresh(t.Context())
			require.NoError(t, err)

			got, ok = ref.Get()
			require.True(t, ok)
			require.Equal(
				t, testItem{
					Text:   "second",
					Number: 2,
				}, got,
			)
		},
	)

	t.Run(
		"preserve previous value on failure", func(t *testing.T) {
			t.Parallel()

			vars := map[string]string{
				"TEXT":   "first",
				"NUMBER": "1",
			}

			var reported Status

			cfg := loadDeferredConfig(
				t,
				WithEnv(lookupFrom(vars)),
				WithResolutionCallback(
					func(_ context.Context, _ string, status Status) {
						reported = status
					},
				),
			)

			ref := &cfg.Nested.Item

			err := ref.Refresh(t.Context())
			require.NoError(t, err)

			previous := ref.Status()

			vars["TEXT"] = "second"
			delete(vars, "NUMBER")

			err = ref.Refresh(t.Context())
			require.ErrorIs(t, err, ErrMissingReference)

			got, ok := ref.Get()
			require.True(t, ok)
			require.Equal(
				t, testItem{
					Text:   "first",
					Number: 1,
				}, got,
			)

			require.True(t, ref.Ready())

			status := ref.Status()

			require.True(t, status.Ready)
			require.False(t, status.Refreshing)
			require.ErrorIs(t, status.LastError, ErrMissingReference)
			require.Equal(t, previous.LastLoadedAt, status.LastLoadedAt)

			require.ErrorIs(t, reported.LastError, ErrMissingReference)
			require.True(t, reported.Ready)
		},
	)

	t.Run(
		"coalesce concurrent refreshes", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					const callers = 3

					release := make(chan struct{})
					lookups := make(chan struct{}, callers)
					callbacks := make(chan struct{}, callers)
					results := make(chan error, callers)

					env := func(_ string) (string, bool) {
						lookups <- struct{}{}

						<-release

						return "value", true
					}

					cfg := loadDeferredConfig(
						t,
						WithResolver(
							schemeEnv,
							Env(env),
							WithMinRefreshInterval(time.Second),
						),
						WithResolutionCallback(
							func(_ context.Context, _ string, _ Status) {
								callbacks <- struct{}{}
							},
						),
					)

					for range callers {
						go func() {
							results <- cfg.Value.Refresh(t.Context())
						}()
					}

					synctest.Wait()

					require.True(t, cfg.Value.Status().Refreshing)
					require.Len(t, lookups, 1)
					require.Empty(t, results)

					close(release)

					synctest.Wait()

					require.Len(t, results, callers)

					for range callers {
						require.NoError(t, <-results)
					}

					require.Len(t, lookups, 1)
					require.Len(t, callbacks, 1)
					require.True(t, cfg.Value.Ready())
				},
			)
		},
	)

	t.Run(
		"rate limited", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					const interval = 10 * time.Second

					value := "first"

					var (
						lookups   int
						callbacks int
					)

					env := func(_ string) (string, bool) {
						lookups++

						return value, true
					}

					cfg := loadDeferredConfig(
						t,
						WithResolver(
							schemeEnv,
							Env(env),
							WithMinRefreshInterval(interval),
						),
						WithResolutionCallback(
							func(_ context.Context, _ string, _ Status) {
								callbacks++
							},
						),
					)

					ref := &cfg.Value

					assertState := func(want string, calls int) {
						t.Helper()

						got, ok := ref.Get()
						require.True(t, ok)
						require.Equal(t, want, got)
						require.Equal(t, calls, lookups)
						require.Equal(t, calls, callbacks)
					}

					err := ref.Refresh(t.Context())
					require.NoError(t, err)
					assertState("first", 1)

					previous := ref.Status()

					value = "second"

					time.Sleep(interval / 2)

					err = ref.Refresh(t.Context())
					require.ErrorIs(t, err, ErrRefreshRateLimited)
					require.Equal(t, previous, ref.Status())
					assertState("first", 1)

					time.Sleep(interval / 2)

					err = ref.Refresh(t.Context())
					require.NoError(t, err)
					assertState("second", 2)
				},
			)
		},
	)

	t.Run(
		"failed refresh counts as attempt", func(t *testing.T) {
			synctest.Test(
				t, func(t *testing.T) {
					vars := map[string]string{}

					cfg := loadDeferredConfig(
						t,
						WithResolver(
							schemeEnv,
							lookupFrom(vars),
							WithMinRefreshInterval(10*time.Second),
						),
					)

					ref := &cfg.Value

					err := ref.Refresh(t.Context())
					require.ErrorIs(t, err, ErrMissingReference)

					vars["VALUE"] = "value"

					err = ref.Refresh(t.Context())
					require.ErrorIs(t, err, ErrRefreshRateLimited)
				},
			)
		},
	)
}

func TestRef_RefreshAutomatic(t *testing.T) {
	synctest.Test(
		t, func(t *testing.T) {
			const interval = 10 * time.Second

			var ref Ref[string]

			ref.init("value", nil, "value", refreshPolicy{minManualInterval: interval}, nil)

			err := ref.Refresh(t.Context())
			require.NoError(t, err)

			previous := ref.Status().LastLoadedAt

			time.Sleep(interval / 2)

			err = ref.refresh(t.Context(), false)
			require.NoError(t, err)
			require.True(t, ref.Status().LastLoadedAt.After(previous))

			time.Sleep(interval / 2)

			err = ref.Refresh(t.Context())
			require.NoError(t, err)
		},
	)
}

func TestRefreshPolicy_Merge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts []resolverOptions
		want refreshPolicy
	}{
		{
			name: "empty options",
			opts: []resolverOptions{{}},
		},
		{
			name: "single resolver",
			opts: []resolverOptions{
				{
					refreshInterval:    30 * time.Second,
					minRefreshInterval: time.Second,
				},
			},
			want: refreshPolicy{
				interval:          30 * time.Second,
				minManualInterval: time.Second,
			},
		},
		{
			name: "multiple resolvers",
			opts: []resolverOptions{
				{
					refreshInterval:    30 * time.Second,
					minRefreshInterval: time.Second,
				},
				{
					refreshInterval:    20 * time.Second,
					minRefreshInterval: 5 * time.Second,
				},
				{
					refreshInterval:    40 * time.Second,
					minRefreshInterval: 2 * time.Second,
				},
			},
			want: refreshPolicy{
				interval:          20 * time.Second,
				minManualInterval: 5 * time.Second,
			},
		},
		{
			name: "ignore zero interval",
			opts: []resolverOptions{
				{
					refreshInterval:    30 * time.Second,
					minRefreshInterval: time.Second,
				},
				{},
			},
			want: refreshPolicy{
				interval:          30 * time.Second,
				minManualInterval: time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				var policy refreshPolicy

				for _, opts := range tt.opts {
					policy.merge(opts)
				}

				require.Equal(t, tt.want, policy)
			},
		)
	}
}
