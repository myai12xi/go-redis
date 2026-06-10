package ratelimit

import (
	"testing"
	"time"
)

func TestRetryAfterAllowed(t *testing.T) {
	r := &Result{Allowed: true, retryAfter: 5}
	if got := r.RetryAfter(); got != 0 {
		t.Errorf("RetryAfter on allowed = %s, want 0", got)
	}
}

func TestResetAfter(t *testing.T) {
	r := &Result{resetAfter: 3}
	if got := r.ResetAfter(); got != 3*time.Second {
		t.Errorf("ResetAfter = %s, want 3s", got)
	}
}
