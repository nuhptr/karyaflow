package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/nuhptr/karyaflow/backend/app/responses"
)

/**
 * tokenBucket tracks remaining request tokens and last activity for one client IP.
 */
type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
}

/**
 * RateLimiter implements a per-IP token bucket middleware to protect API
 * endpoints from brute-force and volumetric abuse.
 */
type RateLimiter struct {
	mutex             sync.Mutex
	buckets           map[string]*tokenBucket
	requestsPerSecond float64
	burst             float64
}

/**
 * NewRateLimiter constructs a RateLimiter allowing requestsPerSecond with
 * the given burst capacity per client IP address.
 */
func NewRateLimiter(requestsPerSecond, burst float64) *RateLimiter {
	return &RateLimiter{
		buckets:           make(map[string]*tokenBucket),
		requestsPerSecond: requestsPerSecond,
		burst:             burst,
	}
}

/**
 * Middleware returns a Fiber handler that rejects requests with HTTP 429 when
 * the caller's token bucket is exhausted.
 */
func (limiter *RateLimiter) Middleware() fiber.Handler {
	return func(fiberContext fiber.Ctx) error {
		if !limiter.allow(fiberContext.IP()) {
			return responses.Error(fiberContext, http.StatusTooManyRequests, "too many requests")
		}

		return fiberContext.Next()
	}
}

/**
 * allow checks and updates the token bucket for clientAddress in a thread-safe manner.
 */
func (limiter *RateLimiter) allow(clientAddress string) bool {
	limiter.mutex.Lock()
	defer limiter.mutex.Unlock()

	now := time.Now()
	if len(limiter.buckets) > 10000 {
		for address, bucket := range limiter.buckets {
			if now.Sub(bucket.lastSeen) > 5*time.Minute {
				delete(limiter.buckets, address)
			}
		}
	}

	bucket, exists := limiter.buckets[clientAddress]
	if !exists {
		limiter.buckets[clientAddress] = &tokenBucket{tokens: limiter.burst - 1, lastSeen: now}

		return true
	}

	elapsed := now.Sub(bucket.lastSeen).Seconds()
	bucket.tokens += elapsed * limiter.requestsPerSecond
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
