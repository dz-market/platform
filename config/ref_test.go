package config

import (
	"context"
	"testing"
	"testing/synctest"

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

			cfg := loadDeferredConfig(t, lookupFrom(vars))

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
				t, lookupFrom(vars),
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
						t, env,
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
}
