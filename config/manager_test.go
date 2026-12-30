package config

import (
	"testing"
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
