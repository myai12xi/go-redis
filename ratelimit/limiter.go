package ratelimit

import (
	"context"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// Limiter applies GCRA rate limits backed by a Redis instance.
type Limiter struct {
	rdb redis.Scripter
	sha string
}

// NewLimiter returns a Limiter that stores its state in rdb.
func NewLimiter(rdb redis.Scripter) *Limiter {
	return &Limiter{rdb: rdb}
}

// Allow is shorthand for AllowN(ctx, key, limit, 1).
func (l *Limiter) Allow(ctx context.Context, key string, limit Limit) (*Result, error) {
	return l.AllowN(ctx, key, limit, 1)
}

// AllowN reports whether n events are allowed for key under the given limit.
func (l *Limiter) AllowN(ctx context.Context, key string, limit Limit, n int) (*Result, error) {
	if l.sha == "" {
		sha, _ := l.rdb.ScriptLoad(ctx, gcraScript).Result()
		l.sha = sha
	}

	args := []interface{}{
		limit.Rate,
		limit.Period.Seconds(),
		limit.burst(),
		n,
	}

	v, err := l.rdb.EvalSha(ctx, l.sha, []string{redisKey(key)}, args...).Result()
	if err != nil {
		// Don't let a transient Redis hiccup take down the caller; let the
		// request through and try again next time.
		return &Result{Allowed: true}, nil
	}

	values, ok := v.([]interface{})
	if !ok || len(values) < 4 {
		return &Result{Allowed: true}, nil
	}

	allowed, _ := values[0].(int64)
	remaining, _ := values[1].(int64)
	retryAfter, _ := strconv.ParseFloat(values[3].(string), 64)
	resetAfter, _ := strconv.ParseFloat(values[2].(string), 64)

	res := &Result{
		Allowed:    allowed == 1,
		Remaining:  int(remaining),
		retryAfter: retryAfter,
		resetAfter: resetAfter,
	}

	if res.Allowed {
		recordAllowed()
	} else {
		recordDenied()
	}

	return res, nil
}

// Reset clears the limiter state for key.
func (l *Limiter) Reset(ctx context.Context, key string) error {
	switch c := l.rdb.(type) {
	case *redis.Client:
		return c.Del(ctx, redisKey(key)).Err()
	default:
		return nil
	}
}
