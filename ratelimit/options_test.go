package ratelimit

import (
	"testing"
	"time"
)

func TestPerHelpers(t *testing.T) {
	tests := []struct {
		name   string
		limit  Limit
		period time.Duration
		rate   int
	}{
		{"per-second", PerSecond(10), time.Second, 10},
		{"per-minute", PerMinute(60), time.Minute, 60},
		{"per-hour", PerHour(1000), time.Hour, 1000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.limit.Period != tt.period {
				t.Errorf("period = %s, want %s", tt.limit.Period, tt.period)
			}
			if tt.limit.Rate != tt.rate {
				t.Errorf("rate = %d, want %d", tt.limit.Rate, tt.rate)
			}
			if tt.limit.burst() != tt.rate {
				t.Errorf("burst = %d, want %d", tt.limit.burst(), tt.rate)
			}
		})
	}
}

func TestEmissionInterval(t *testing.T) {
	if got := PerSecond(100).emissionInterval(); got != 10*time.Millisecond {
		t.Errorf("emissionInterval = %s, want 10ms", got)
	}
}

func TestLimitIsZero(t *testing.T) {
	if !(Limit{}).IsZero() {
		t.Error("empty limit should be zero")
	}
	if PerSecond(1).IsZero() {
		t.Error("PerSecond(1) should not be zero")
	}
}
