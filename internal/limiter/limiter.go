package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TokenBucketLimiter implements a distributed token bucket rate limiter
type TokenBucketLimiter struct {
	rdb       *redis.Client
	rate      int           // requests per interval
	interval  time.Duration // interval duration
	maxTokens int           // burst capacity
}

// NewTokenBucketLimiter creates a new limiter
func NewTokenBucketLimiter(rdb *redis.Client, rate int, interval time.Duration) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		rdb:       rdb,
		rate:      rate,
		interval:  interval,
		maxTokens: rate, // Usually burst equals rate for simple cases, can be configured separately
	}
}

// luaScript is the heart of the limiter.
// Algorithm:
// 1. Get current tokens and last refill time.
// 2. Calculate tokens to add based on time elapsed since last refill.
// 3. Update tokens (clamped to max_tokens).
// 4. If tokens >= 1, decrement and allow. Else, deny.
// KEYS[1] = bucket key (e.g. "rate_limit:<ip>")
// ARGV[1] = rate (tokens/interval)
// ARGV[2] = interval in milliseconds
// ARGV[3] = max tokens
// ARGV[4] = current time in milliseconds (passed from Go to ensure consistency, though Redis time is often used too)
// ARGV[5] = tokens to consume (usually 1)
const luaScript = `
local key = KEYS[1]
local rate = tonumber(ARGV[1])
local interval = tonumber(ARGV[2])
local max_tokens = tonumber(ARGV[3])
local now = tonumber(ARGV[4])
local consume = tonumber(ARGV[5])

-- Get bucket state: [tokens, last_refill_timestamp]
local data = redis.call("HMGET", key, "tokens", "last_refill")
local tokens = tonumber(data[1])
local last_refill = tonumber(data[2])

if not tokens then
    tokens = max_tokens
    last_refill = now
end

-- Refill tokens
if last_refill and now > last_refill then
    local elapsed = now - last_refill
    -- Calculate tokens to add: (elapsed / interval) * rate ? 
    -- Actually, rate is X tokens PER interval. 
    -- So refill rate is (rate / interval) tokens per ms.
    -- tokens_to_add = elapsed * (rate / interval)
    
    local tokens_to_add = (elapsed * rate) / interval
    tokens = math.min(max_tokens, tokens + tokens_to_add)
    last_refill = now -- Reset last refill to now because we just calculated up to now
end

local allowed = 0
local remaining = tokens

if tokens >= consume then
    allowed = 1
    tokens = tokens - consume
    remaining = tokens
    -- Save new state
    -- Set expiry to a reasonable time (e.g., 2 intervals) to avoid stale keys cluttering Redis
    redis.call("HMSET", key, "tokens", tokens, "last_refill", last_refill)
    redis.call("PEXPIRE", key, interval * 2) 
else
    allowed = 0
    -- Can't update last_refill if we didn't refill enough to help? 
    -- Actually we did the refill check above, so we should save the refilled state even if denied
     redis.call("HMSET", key, "tokens", tokens, "last_refill", last_refill)
     redis.call("PEXPIRE", key, interval * 2)
end

return {allowed, remaining}
`

// Allow checks if the request is allowed for the given key (IP)
// Returns true if allowed, and the number of remaining tokens
func (l *TokenBucketLimiter) Allow(ctx context.Context, key string) (bool, float64, error) {
	now := time.Now().UnixMilli()

	// Execute Lua script
	cmd := l.rdb.Eval(ctx, luaScript, []string{key},
		l.rate,
		l.interval.Milliseconds(),
		l.maxTokens,
		now,
		1, // consume 1 token
	)

	result, err := cmd.Result()
	if err != nil {
		return false, 0, err
	}

	resSlice, ok := result.([]interface{})
	if !ok || len(resSlice) != 2 {
		return false, 0, fmt.Errorf("invalid response from lua script")
	}

	allowedVal, _ := resSlice[0].(int64)
	// tokens might be float in calculation but often stored/returned as string or int depending on Lua logic.
	// In our Lua script tokens is number. redis.Eval returns standard Go types.
	// Let's being careful with types.

	// Actually in Lua: return {allowed, remaining}.
	// allowed is 0 or 1.

	allowed := allowedVal == 1

	// Remaining tokens
	var remaining float64
	// Handle potential return type differences
	switch v := resSlice[1].(type) {
	case int64:
		remaining = float64(v)
	case float64:
		remaining = v
	case string:
		// Shouldn't happen given it's a number in Lua but safe to handle?
	}

	return allowed, remaining, nil
}
