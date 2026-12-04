package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nuhptr/karyaflow/backend/internal/views"
)

type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
}

/**
 * RateLimiter implements a per-IP token bucket middleware to protect API
 * endpoints from brute-force and volumetric abuse.
 */
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucket
	rate    float64
	burst   float64
}

/**
 * NewRateLimiter constructs a RateLimiter allowing rate requests per second
 * with the given burst capacity per client IP address.
 */
func NewRateLimiter(rate, burst float64) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*tokenBucket),
		rate:    rate,
		burst:   burst,
	}
}

/**
 * Middleware returns a Gin handler that rejects requests with HTTP 429 when
 * the caller's token bucket is exhausted.
 */
func (limiter *RateLimiter) Middleware() gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		if !limiter.allow(clientIP(ginCtx.Request)) {
			views.Error(ginCtx, http.StatusTooManyRequests, "rate limit exceeded")
			ginCtx.Abort()
			return
		}
		ginCtx.Next()
	}
}

/**
 * allow checks and updates the token bucket for clientAddr in a thread-safe manner.
 */
func (limiter *RateLimiter) allow(clientAddr string) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	now := time.Now()
	if len(limiter.buckets) > 10000 {
		for addr, bucket := range limiter.buckets {
			if now.Sub(bucket.lastSeen) > 5*time.Minute {
				delete(limiter.buckets, addr)
			}
		}
	}

	bucket, exists := limiter.buckets[clientAddr]
	if !exists {
		limiter.buckets[clientAddr] = &tokenBucket{tokens: limiter.burst - 1, lastSeen: now}
		return true
	}

	elapsed := now.Sub(bucket.lastSeen).Seconds()
	bucket.tokens += elapsed * limiter.rate
	if bucket.tokens > limiter.burst {
		bucket.tokens = limiter.burst
	}
	bucket.lastSeen = now

	if bucket.tokens < 1 {
		return false
	}
	bucket.tokens--
	return true
}

/**
 * clientIP extracts the remote host IP from the incoming HTTP request.
 */
func clientIP(req *http.Request) string {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}
	return host
}
