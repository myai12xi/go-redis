package ratelimit

import (
	"fmt"
	"time"
)

// Limit describes the maximum number of events (Rate) allowed over a window of
// length Period, with an optional Burst that lets callers consume up to Burst
// events in a single instant before throttling kicks in.
type Limit struct {
	Rate   int
	Burst  int
	Period time.Duration
}

func (l Limit) String() string {
	return fmt.Sprintf("%d req/%s (burst %d)", l.Rate, l.Period, l.Burst)
}

// IsZero reports whether the limit is the zero value.
func (l Limit) IsZero() bool {
	return l == Limit{}
}

// PerSecond allows rate events per second with a matching burst.
func PerSecond(rate int) Limit {
	return Limit{Rate: rate, Period: time.Second, Burst: rate}
}

// PerMinute allows rate events per minute with a matching burst.
func PerMinute(rate int) Limit {
	return Limit{Rate: rate, Period: time.Minute, Burst: rate}
}

// PerHour allows rate events per hour with a matching burst.
func PerHour(rate int) Limit {
	return Limit{Rate: rate, Period: time.Hour, Burst: rate}
}

// emissionInterval is the steady-state spacing between two allowed events.
func (l Limit) emissionInterval() time.Duration {
	return l.Period / time.Duration(l.Rate)
}

// burst returns the effective burst, defaulting to Rate when unset.
func (l Limit) burst() int {
	if l.Burst == 0 {
		return l.Rate
	}
	return l.Burst
}
