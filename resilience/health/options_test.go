package health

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
					FailureThreshold:  1,
					RecoveryThreshold: 1,
				}, opts,
			)
		},
	)

	t.Run(
		"preserve custom values", func(t *testing.T) {
			opts := Options{
				Period:            5 * time.Second,
				Timeout:           30 * time.Second,
				FailureThreshold:  3,
				RecoveryThreshold: 5,
			}
			opts.setDefaults()

			require.Equal(t, 5*time.Second, opts.Period)
			require.Equal(t, 30*time.Second, opts.Timeout)
			require.Equal(t, 3, opts.FailureThreshold)
			require.Equal(t, 5, opts.RecoveryThreshold)
		},
	)

	t.Run(
		"inherit missing values", func(t *testing.T) {
			opts := Options{
				FailureThreshold: 3,
			}
			opts.setDefaults()

			require.Equal(
				t, Options{
					FailureThreshold:  3,
					RecoveryThreshold: 1,
				}, opts,
			)
		},
	)
}

func TestOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(opts *Options)
		wantErr bool
	}{
		{
			name: "success",
		},
		{
			name: "zero period",
			modify: func(opts *Options) {
				opts.Period = 0
			},
			wantErr: true,
		},
		{
			name: "negative period",
			modify: func(opts *Options) {
				opts.Period = -5 * time.Second
			},
			wantErr: true,
		},
		{
			name: "zero timeout",
			modify: func(opts *Options) {
				opts.Timeout = 0
			},
			wantErr: true,
		},
		{
			name: "negative timeout",
			modify: func(opts *Options) {
				opts.Timeout = -5 * time.Second
			},
			wantErr: true,
		},
		{
			name: "negative failure threshold",
			modify: func(opts *Options) {
				opts.FailureThreshold = -5
			},
			wantErr: true,
		},
		{
			name: "negative recovery threshold",
			modify: func(opts *Options) {
				opts.RecoveryThreshold = -5
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				opts := Options{
					Period:  5 * time.Second,
					Timeout: 30 * time.Second,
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

func TestDependencyOptions_SetDefaults(t *testing.T) {
	defaults := Options{
		Timeout:           30 * time.Second,
		FailureThreshold:  3,
		RecoveryThreshold: 5,
	}

	t.Run(
		"empty options", func(t *testing.T) {
			opts := DependencyOptions{}
			opts.setDefaults(defaults)

			require.Equal(
				t, DependencyOptions{
					Timeout:           defaults.Timeout,
					FailureThreshold:  defaults.FailureThreshold,
					RecoveryThreshold: defaults.RecoveryThreshold,
				}, opts,
			)
		},
	)

	t.Run(
		"preserve custom values", func(t *testing.T) {
			opts := DependencyOptions{
				Timeout:           20 * time.Second,
				FailureThreshold:  4,
				RecoveryThreshold: 6,
			}
			opts.setDefaults(defaults)

			require.Equal(t, 20*time.Second, opts.Timeout)
			require.Equal(t, 4, opts.FailureThreshold)
			require.Equal(t, 6, opts.RecoveryThreshold)
		},
	)

	t.Run(
		"inherit missing values", func(t *testing.T) {
			opts := DependencyOptions{
				FailureThreshold: 4,
			}
			opts.setDefaults(defaults)

			require.Equal(
				t, DependencyOptions{
					Timeout:           defaults.Timeout,
					FailureThreshold:  4,
					RecoveryThreshold: defaults.RecoveryThreshold,
				}, opts,
			)
		},
	)
}

func TestDependencyOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(opts *DependencyOptions)
		wantErr bool
	}{
		{
			name: "success",
		},
		{
			name: "zero timeout",
			modify: func(opts *DependencyOptions) {
				opts.Timeout = 0
			},
			wantErr: true,
		},
		{
			name: "negative timeout",
			modify: func(opts *DependencyOptions) {
				opts.Timeout = -5 * time.Second
			},
			wantErr: true,
		},
		{
			name: "negative failure threshold",
			modify: func(opts *DependencyOptions) {
				opts.FailureThreshold = -5
			},
			wantErr: true,
		},
		{
			name: "negative recovery threshold",
			modify: func(opts *DependencyOptions) {
				opts.RecoveryThreshold = -5
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				opts := DependencyOptions{
					Timeout: 30 * time.Second,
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
