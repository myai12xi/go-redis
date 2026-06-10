package ratelimit

import "time"

// Result is the outcome of a single rate-limit check.
type Result struct {
	// Allowed reports whether the request may proceed.
	Allowed bool

	// Remaining is the number of requests that can still be made before the
	// limiter starts throttling.
	Remaining int

	// retryAfter is how long the caller should wait before retrying, in
	// fractional seconds as returned by the GCRA script.
	retryAfter float64

	// resetAfter is how long until the limiter fully resets, in fractional
	// seconds.
	resetAfter float64
}

// RetryAfter returns how long the caller should wait before retrying a denied
// request. It is zero when the request was allowed.
func (r *Result) RetryAfter() time.Duration {
	if r.Allowed {
		return 0
	}
	return time.Duration(r.retryAfter) * time.Second
}

// ResetAfter returns how long until the limiter is fully replenished.
func (r *Result) ResetAfter() time.Duration {
	return time.Duration(r.resetAfter) * time.Second
}
