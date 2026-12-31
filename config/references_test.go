package config

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestStart(t *testing.T) {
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

			cfg := loadDeferredConfig(
				t,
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

			refs, err := Start(t.Context(), &cfg)
			require.NoError(t, err)

			synctest.Wait()

			require.True(t, cfg.Nested.Item.Ready())
			require.False(t, cfg.Value.Ready())

			require.False(t, refs.Ready())
			require.ErrorIs(t, refs.Check(t.Context()), ErrReferencesNotReady)

			require.Len(t, paths, 1)
			require.Equal(t, "nested.item", <-paths)

			close(release)

			synctest.Wait()

			require.True(t, cfg.Value.Ready())
			require.True(t, refs.Ready())
			require.NoError(t, refs.Check(t.Context()))

			require.Len(t, paths, 1)
			require.Equal(t, "value", <-paths)

			got, ok := cfg.Value.Get()
			require.True(t, ok)
			require.Equal(t, "value", got)

			err = cfg.Value.Refresh(t.Context())
			require.NoError(t, err)
		},
	)
}
