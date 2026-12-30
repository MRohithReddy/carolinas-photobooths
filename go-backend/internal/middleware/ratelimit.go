package middleware

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter enforces a sliding-window per-IP request limit.
type RateLimiter struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	now         func() time.Time
	requests    map[string][]time.Time
	lastCleanup time.Time
}

// NewRateLimiter creates an in-memory sliding-window rate limiter allowing
// at most limit requests per window for each client IP address.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	nowFn := time.Now
	return &RateLimiter{
		limit:       limit,
		window:      window,
		now:         nowFn,
		requests:    make(map[string][]time.Time),
		lastCleanup: nowFn(),
	}
}

// Allow reports whether a request from ip is permitted under the limit.
// When denied, retryAfter indicates how long the client must wait before retrying.
func (rl *RateLimiter) Allow(ip string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	cutoff := now.Add(-rl.window)

	if now.Sub(rl.lastCleanup) >= rl.window {
		rl.cleanup(cutoff)
		rl.lastCleanup = now
	}

	active := pruneTimestamps(rl.requests[ip], cutoff)

	if len(active) >= rl.limit {
		rl.requests[ip] = active
		if len(active) == 0 {
			return false, rl.window
		}
		retryAfter := active[0].Add(rl.window).Sub(now)
		if retryAfter < 0 {
			retryAfter = 0
		}
		return false, retryAfter
	}

	rl.requests[ip] = append(active, now)
	return true, 0
}

func (rl *RateLimiter) cleanup(cutoff time.Time) {
	for ip, timestamps := range rl.requests {
		active := pruneTimestamps(timestamps, cutoff)
		if len(active) == 0 {
			delete(rl.requests, ip)
			continue
		}
		rl.requests[ip] = active
	}
}

func pruneTimestamps(timestamps []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(timestamps) && !timestamps[idx].After(cutoff) {
		idx++
	}
	if idx == 0 {
		return timestamps
	}
	remaining := copy(timestamps, timestamps[idx:])
	return timestamps[:remaining]
}

// Middleware returns a Gin middleware that rate-limits requests by client IP.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter := rl.Allow(c.ClientIP())
		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			unit := "seconds"
			if seconds == 1 {
				unit = "second"
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": fmt.Sprintf("Too many requests. Please try again in %d %s.", seconds, unit),
			})
			return
		}
		c.Next()
	}
}
