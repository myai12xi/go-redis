package ratelimit

const keyPrefix = "ratelimit:"

// redisKey builds the Redis key used to store the GCRA theoretical arrival
// time for a given user-supplied key.
func redisKey(key string) string {
	return keyPrefix + key
}
