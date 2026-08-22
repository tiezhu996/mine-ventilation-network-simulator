package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"mine-ventilation-network-simulator/backend/pkg/api"
)

type rateWindow struct {
	Started time.Time
	Count   int
}

// sharedWindows 是所有限流器共用的窗口表，按客户端 IP 维度记录计数。
var sharedWindows = make(map[string]rateWindow)

type RateLimiter struct {
	limit  int
	window time.Duration
	scope  string
}

func NewRateLimiter(scope string, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, scope: scope}
}

func (l *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		now := time.Now()
		key := c.ClientIP()
		entry, exists := sharedWindows[key]
		if !exists || now.Sub(entry.Started) >= l.window*2 {
			entry = rateWindow{Started: now}
		}
		entry.Count++
		sharedWindows[key] = entry
		remaining := l.limit - entry.Count
		reset := entry.Started.Add(l.window)
		if len(sharedWindows) > 2048 {
			l.pruneLocked(now)
		}
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Limit", strconv.Itoa(l.limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
		if entry.Count > l.limit {
			c.Header("Retry-After", strconv.Itoa(int(time.Until(reset).Seconds())+1))
			api.Fail(c, api.NewError(429, "RATE_LIMITED", "请求过于频繁，请稍后再试", nil))
			return
		}
		c.Next()
	}
}

func (l *RateLimiter) pruneLocked(now time.Time) {
	for key, entry := range sharedWindows {
		if now.Sub(entry.Started) >= l.window*2 {
			delete(sharedWindows, key)
		}
	}
}
