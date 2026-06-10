package ratelimit

import "errors"

var (
	// ErrInvalidKey is returned when an empty key is passed to the limiter.
	ErrInvalidKey = errors.New("ratelimit: key must not be empty")

	// ErrInvalidCost is returned when a non-positive cost is requested.
	ErrInvalidCost = errors.New("ratelimit: cost must be positive")

	// ErrInvalidLimit is returned when a Limit has a non-positive rate.
	ErrInvalidLimit = errors.New("ratelimit: rate must be positive")
)
