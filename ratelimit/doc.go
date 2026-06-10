// Package ratelimit implements a Redis-backed rate limiter using the GCRA
// (Generic Cell Rate Algorithm) leaky-bucket algorithm.
//
// A single Lua script performs the read-modify-write atomically on the Redis
// server, so the limiter is safe to use from many processes against the same
// Redis instance.
//
//	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
//	limiter := ratelimit.NewLimiter(rdb)
//	res, err := limiter.Allow(ctx, "user:123", ratelimit.PerMinute(60))
//	if err != nil {
//		return err
//	}
//	if !res.Allowed {
//		time.Sleep(res.RetryAfter())
//	}
package ratelimit
