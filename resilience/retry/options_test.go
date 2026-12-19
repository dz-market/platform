package retry

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOptions_SetDefaults(t *testing.T) {
	t.Run(
		"empty options", func(t *testing.T) {
			opts := Options{}
			opts.setDefaults()

			require.Equal(
				t, Options{
					InitialBackoff: 500 * time.Millisecond,
					MaxBackoff:     5 * time.Second,
					Multiplier:     2,
				}, opts,
			)
		},
	)

	t.Run(
		"preserve custom values", func(t *testing.T) {
			opts := Options{
				InitialBackoff: time.Second,
				Timeout:        30 * time.Second,
				Multiplier:     1.5,
				Jitter:         0.2,
				Retryable:      func(error) bool { return true },
			}
			opts.setDefaults()

			require.Equal(t, time.Second, opts.InitialBackoff)
			require.Equal(t, 5*time.Second, opts.MaxBackoff)
			require.Equal(t, 30*time.Second, opts.Timeout)
			require.InDelta(t, 1.5, opts.Multiplier, 0)
			require.InDelta(t, 0.2, opts.Jitter, 0)
			require.NotNil(t, opts.Retryable)
			require.True(t, opts.Retryable(nil))
		},
	)
}

func TestOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Options)
		wantErr bool
	}{
		{
			name: "success",
		},
		{
			name: "negative initial backoff",
			modify: func(o *Options) {
				o.InitialBackoff = -time.Second
			},
			wantErr: true,
		},
		{
			name: "negative max backoff",
			modify: func(o *Options) {
				o.MaxBackoff = -time.Second
			},
			wantErr: true,
		},
		{
			name: "max backoff below initial backoff",
			modify: func(o *Options) {
				o.MaxBackoff = 100 * time.Millisecond
			},
			wantErr: true,
		},
		{
			name: "equal backoffs",
			modify: func(o *Options) {
				o.MaxBackoff = o.InitialBackoff
			},
		},
		{
			name: "missing timeout",
			modify: func(o *Options) {
				o.Timeout = 0
			},
			wantErr: true,
		},
		{
			name: "negative timeout",
			modify: func(o *Options) {
				o.Timeout = -time.Second
			},
			wantErr: true,
		},
		{
			name: "multiplier below one",
			modify: func(o *Options) {
				o.Multiplier = 0.5
			},
			wantErr: true,
		},
		{
			name: "constant backoff",
			modify: func(o *Options) {
				o.Multiplier = 1
			},
		},
		{
			name: "negative jitter",
			modify: func(o *Options) {
				o.Jitter = -0.1
			},
			wantErr: true,
		},
		{
			name: "jitter above one",
			modify: func(o *Options) {
				o.Jitter = 1.1
			},
			wantErr: true,
		},
		{
			name: "disabled jitter",
			modify: func(o *Options) {
				o.Jitter = 0
			},
		},
		{
			name: "maximum jitter",
			modify: func(o *Options) {
				o.Jitter = 1
			},
		},
		{
			name: "missing retryable",
			modify: func(o *Options) {
				o.Retryable = nil
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				opts := Options{
					InitialBackoff: 500 * time.Millisecond,
					MaxBackoff:     5 * time.Second,
					Timeout:        30 * time.Second,
					Multiplier:     2,
					Jitter:         0.2,
					Retryable:      func(error) bool { return true },
				}

				if tt.modify != nil {
					tt.modify(&opts)
				}

				err := opts.validate()

				if tt.wantErr {
					require.Error(t, err)

					return
				}

				require.NoError(t, err)
			},
		)
	}
}
