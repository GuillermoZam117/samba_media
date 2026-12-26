package agent

import "time"

// Backoff returns an exponential delay capped at max, with bounded jitter.
// attempt is zero-based. randFloat must return a value in [0,1).
func Backoff(attempt int, base, max time.Duration, jitterFrac float64, randFloat func() float64) time.Duration {
	if base <= 0 {
		base = time.Second
	}
	if max <= 0 || max < base {
		max = base
	}
	if attempt < 0 {
		attempt = 0
	}
	if attempt > 30 {
		attempt = 30
	}
	if jitterFrac < 0 {
		jitterFrac = 0
	}
	if jitterFrac > 1 {
		jitterFrac = 1
	}
	delay := base
	for i := 0; i < attempt && delay < max; i++ {
		if delay > max/2 {
			delay = max
			break
		}
		delay *= 2
	}
	if delay > max {
		delay = max
	}
	if jitterFrac > 0 && randFloat != nil {
		r := randFloat()
		if r < 0 {
			r = 0
		}
		if r >= 1 {
			r = 0.999999
		}
		factor := 1 + (r*2-1)*jitterFrac
		delay = time.Duration(float64(delay) * factor)
		if delay < 0 {
			delay = 0
		}
		if delay > max {
			delay = max
		}
	}
	return delay
}
