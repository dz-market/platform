package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestResolverOptions_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    resolverOptions
		wantErr bool
	}{
		{
			name: "success",
			opts: resolverOptions{
				refreshInterval:    30 * time.Second,
				minRefreshInterval: time.Second,
			},
		},
		{
			name: "empty options",
		},
		{
			name: "negative refresh interval",
			opts: resolverOptions{
				refreshInterval: -time.Second,
			},
			wantErr: true,
		},
		{
			name: "negative min refresh interval",
			opts: resolverOptions{
				minRefreshInterval: -time.Second,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				err := tt.opts.validate()

				if tt.wantErr {
					require.Error(t, err)

					return
				}

				require.NoError(t, err)
			},
		)
	}
}
