package ratelimit

// gcraScript implements the Generic Cell Rate Algorithm (leaky bucket) on the
// Redis server so that the read-modify-write is atomic across clients.
//
// KEYS[1] = the limiter key.
// ARGV[1] = rate, ARGV[2] = period in seconds, ARGV[3] = burst, ARGV[4] = cost.
//
// It returns {allowed, remaining, retry_after, reset_after}.
const gcraScript = `
local rate   = tonumber(ARGV[1])
local period = tonumber(ARGV[2])
local burst  = tonumber(ARGV[3])
local cost   = tonumber(ARGV[4])

local emission_interval = period / rate
local burst_offset      = emission_interval * burst

local now = redis.call("TIME")
now = now[1] + (now[2] / 1000000)

local tat = redis.call("GET", KEYS[1])
if not tat then
  tat = now
else
  tat = tonumber(tat)
end

local new_tat = math.max(tat, now) + emission_interval * cost
local allow_at = new_tat - burst_offset
local diff = now - allow_at

local remaining = math.floor(diff / emission_interval)
local allowed = 0
local retry_after = -1.0

if remaining >= 0 then
  allowed = 1
  redis.call("SET", KEYS[1], new_tat)
else
  retry_after = -diff
end

local reset_after = new_tat - now
return {allowed, remaining, tostring(retry_after), tostring(reset_after)}
`
