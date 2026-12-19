package retry

import (
	"math/rand/v2"
	"time"
)

func nextBackoff(currentBackoff, maxBackoff time.Duration, multiplier float64) time.Duration {
	next := float64(currentBackoff) * multiplier

	if next >= float64(maxBackoff) {
		return maxBackoff
	}

	return time.Duration(next)
}

func applyJitter(backoff, maxBackoff time.Duration, jitter float64) time.Duration {
	if jitter == 0 {
		return backoff
	}

	minFactor := 1 - jitter
	maxFactor := 1 + jitter

	// #nosec G404 -- Retry jitter does not require cryptographically secure randomness.
	factor := minFactor + rand.Float64()*(maxFactor-minFactor)

	delay := float64(backoff) * factor

	if delay >= float64(maxBackoff) {
		return maxBackoff
	}

	return time.Duration(delay)
}
