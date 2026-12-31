package config

import (
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExpander_RefreshPolicy(t *testing.T) {
	t.Parallel()

	e := newExpander(
		map[string]registeredResolver{
			schemeEnv: {
				resolver: Env(noLookup),
				opts: resolverOptions{
					refreshInterval:    30 * time.Second,
					minRefreshInterval: time.Second,
				},
			},
		},
	)

	tests := []struct {
		name    string
		node    any
		tag     reflect.StructTag
		want    refreshPolicy
		wantErr error
	}{
		{
			name: "without tag",
			node: "${env:VALUE}",
			want: refreshPolicy{
				interval:          30 * time.Second,
				minManualInterval: time.Second,
			},
		},
		{
			name: "refresh enabled",
			node: "${env:VALUE}",
			tag:  `config:"refresh=true"`,
			want: refreshPolicy{
				interval:          30 * time.Second,
				minManualInterval: time.Second,
			},
		},
		{
			name: "refresh disabled",
			node: "${env:VALUE}",
			tag:  `config:"refresh=false"`,
			want: refreshPolicy{
				minManualInterval: time.Second,
			},
		},
		{
			name:    "invalid tag",
			node:    "${env:VALUE}",
			tag:     `config:"refresh=invalid"`,
			wantErr: ErrInvalidConfig,
		},
		{
			name:    "invalid reference",
			node:    "${unknown:VALUE}",
			tag:     `config:"refresh=false"`,
			wantErr: ErrInvalidReference,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				got, err := e.refreshPolicy(tt.node, tt.tag)

				if tt.wantErr != nil {
					require.ErrorIs(t, err, tt.wantErr)
					require.Empty(t, got)

					return
				}

				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			},
		)
	}
}
