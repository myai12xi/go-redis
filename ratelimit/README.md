# ratelimit

A Redis-backed rate limiter for `go-redis`, implementing the Generic Cell Rate
Algorithm (GCRA). The full read-modify-write runs inside a single Lua script so
the limiter behaves correctly even when many processes share one Redis instance.

## Usage

```go
rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
limiter := ratelimit.NewLimiter(rdb)

res, err := limiter.Allow(ctx, "user:123", ratelimit.PerMinute(60))
if err != nil {
    return err
}
if !res.Allowed {
    // tell the client when to come back
    w.Header().Set("Retry-After", strconv.Itoa(int(res.RetryAfter().Seconds())))
    return ErrTooManyRequests
}
```

## Limits

| Helper          | Meaning                       |
| --------------- | ----------------------------- |
| `PerSecond(n)`  | `n` requests / second         |
| `PerMinute(n)`  | `n` requests / minute         |
| `PerHour(n)`    | `n` requests / hour           |

Pass a custom `Limit{Rate, Burst, Period}` for finer control over burst size.

## Operational metrics

`ratelimit.Stats()` returns the process-wide allowed / denied counts.
