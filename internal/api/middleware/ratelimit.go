package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// RateLimiter implements a simple rate limiting middleware
type RateLimiter struct {
	clients          map[string]*tokenBucket
	mu               sync.Mutex
	rate             int         // requests per second
	burst            int         // maximum burst size
	logger           *zap.Logger
	trustedProxies   []string   // list of trusted proxy IPs/CIDRs
	blockHeaderSpoofing bool    // whether to block header-based IP manipulation
}

// tokenBucket represents a token bucket for rate limiting
type tokenBucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter creates a new rate limiter
// rate is the number of tokens added per second
// burst is the maximum number of tokens that can be accumulated
func NewRateLimiter(rate, burst int, logger *zap.Logger) *RateLimiter {
	return &RateLimiter{
		clients:           make(map[string]*tokenBucket),
		rate:              rate,
		burst:             burst,
		logger:            logger,
		trustedProxies:    []string{"127.0.0.1", "::1"}, // Trust localhost by default
		blockHeaderSpoofing: true,
	}
}

// WithTrustedProxies sets the list of trusted proxy IPs
func (rl *RateLimiter) WithTrustedProxies(proxies []string) *RateLimiter {
	rl.trustedProxies = proxies
	return rl
}

// WithHeaderSpoofingProtection enables or disables header-based IP manipulation blocking
func (rl *RateLimiter) WithHeaderSpoofingProtection(enabled bool) *RateLimiter {
	rl.blockHeaderSpoofing = enabled
	return rl
}

// isTrustedProxy checks if the given IP is in the trusted proxies list
func (rl *RateLimiter) isTrustedProxy(ip string) bool {
	// Parse the IP
	clientIP := net.ParseIP(ip)
	if clientIP == nil {
		return false
	}

	// Check against trusted proxies
	for _, trusted := range rl.trustedProxies {
		// Check if it's a CIDR notation
		if strings.Contains(trusted, "/") {
			_, ipNet, err := net.ParseCIDR(trusted)
			if err != nil {
				continue
			}
			if ipNet.Contains(clientIP) {
				return true
			}
		} else {
			// Exact match
			if trusted == ip {
				return true
			}
		}
	}
	return false
}

// Middleware returns chi.v5 compatible middleware function
func (rl *RateLimiter) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Use direct connection address only for rate-limit keying.
			// Upstream middleware (e.g. chi RealIP) may already rewrite RemoteAddr.
			directIP, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				directIP = r.RemoteAddr
			}
			effectiveIP := directIP

			var currentTokens float64

			rl.mu.Lock()
			bucket, exists := rl.clients[effectiveIP]
			if !exists {
				bucket = &tokenBucket{
					tokens: float64(rl.burst),
					last:   time.Now(),
				}
				rl.clients[effectiveIP] = bucket
			}

			// Refill tokens based on time elapsed
			elapsed := time.Since(bucket.last)
			tokens := elapsed.Seconds() * float64(rl.rate)
			bucket.tokens += tokens
			if bucket.tokens > float64(rl.burst) {
				bucket.tokens = float64(rl.burst)
			}
			bucket.last = time.Now()

			// Check if request is allowed
			if bucket.tokens < 1 {
				currentTokens = bucket.tokens
				rl.mu.Unlock()

				rl.logger.Warn("Rate limit exceeded",
					zap.String("ip", effectiveIP),
					zap.String("path", r.URL.Path),
					zap.Float64("tokens", currentTokens),
				)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"Rate limit exceeded","code":"RATE_LIMITED"}`))
				return
			}

			bucket.tokens--
			currentTokens = bucket.tokens
			rl.mu.Unlock()

			// Add rate limit headers
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(rl.burst))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(int(currentTokens)))

			next.ServeHTTP(w, r)
		})
	}
}

// cleanupOldBuckets removes buckets that haven't been used recently
// This should be called periodically to prevent memory leaks
func (rl *RateLimiter) cleanupOldBuckets(maxAge time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for ip, bucket := range rl.clients {
		if now.Sub(bucket.last) > maxAge {
			delete(rl.clients, ip)
		}
	}

	rl.logger.Debug("Rate limiter cleanup",
		zap.Int("active_clients", len(rl.clients)),
	)
}

// StartCleanup starts a goroutine that periodically cleans up old buckets
func (rl *RateLimiter) StartCleanup(interval time.Duration, maxAge time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			rl.cleanupOldBuckets(maxAge)
		}
	}()
	rl.logger.Info("Rate limiter cleanup started",
		zap.Duration("interval", interval),
		zap.Duration("max_age", maxAge),
	)
}