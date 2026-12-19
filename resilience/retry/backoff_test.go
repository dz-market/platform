package retry

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNextBackoff(t *testing.T) {
	tests := []struct {
		name           string
		currentBackoff time.Duration
		maxBackoff     time.Duration
		multiplier     float64
		want           time.Duration
	}{
		{
			name:           "success",
			currentBackoff: time.Second,
			maxBackoff:     5 * time.Second,
			multiplier:     1.5,
			want:           1500 * time.Millisecond,
		},
		{
			name:           "exceed maximum",
			currentBackoff: 2 * time.Second,
			maxBackoff:     3 * time.Second,
			multiplier:     2,
			want:           3 * time.Second,
		},
		{
			name:           "prevent overflow",
			currentBackoff: math.MaxInt64/2 + 1,
			maxBackoff:     math.MaxInt64,
			multiplier:     2,
			want:           math.MaxInt64,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got := nextBackoff(tt.currentBackoff, tt.maxBackoff, tt.multiplier)

				require.Equal(t, tt.want, got)
			},
		)
	}
}

func TestApplyJitter(t *testing.T) {
	tests := []struct {
		name       string
		backoff    time.Duration
		maxBackoff time.Duration
		jitter     float64
		wantMin    time.Duration
		wantMax    time.Duration
	}{
		{
			name:       "disabled",
			backoff:    time.Second,
			maxBackoff: 5 * time.Second,
			jitter:     0,
			wantMin:    time.Second,
			wantMax:    time.Second,
		},
		{
			name:       "success",
			backoff:    time.Second,
			maxBackoff: 5 * time.Second,
			jitter:     0.2,
			wantMin:    800 * time.Millisecond,
			wantMax:    1200 * time.Millisecond,
		},
		{
			name:       "capped",
			backoff:    5 * time.Second,
			maxBackoff: 5 * time.Second,
			jitter:     0.2,
			wantMin:    4 * time.Second,
			wantMax:    5 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got := applyJitter(tt.backoff, tt.maxBackoff, tt.jitter)

				require.GreaterOrEqual(t, got, tt.wantMin)
				require.LessOrEqual(t, got, tt.wantMax)
			},
		)
	}
}
