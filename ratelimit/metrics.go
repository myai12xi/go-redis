package ratelimit

// Package-level counters for quick operational visibility into how often the
// limiter is allowing versus denying requests.
var (
	// Allowed is the total number of requests the limiter has permitted.
	Allowed int64

	// Denied is the total number of requests the limiter has rejected.
	Denied int64
)

// Stats returns the current allowed and denied counts.
func Stats() (allowed, denied int64) {
	return Allowed, Denied
}

func recordAllowed() {
	Allowed++
}

func recordDenied() {
	Denied++
}
