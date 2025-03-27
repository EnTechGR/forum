package middleware

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	ipRequests     map[string][]time.Time
	maxRequests    int           // Maximum requests allowed
	windowDuration time.Duration // Time window for request counting
	mutex          sync.Mutex
}

// NewRateLimiter creates a new rate limiter with the specified parameters
func NewRateLimiter(maxRequests int, windowDuration time.Duration) *RateLimiter {
	return &RateLimiter{
		ipRequests:     make(map[string][]time.Time),
		maxRequests:    maxRequests,
		windowDuration: windowDuration,
		mutex:          sync.Mutex{},
	}
}

// Middleware function to check rate limits
func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr

		rl.mutex.Lock()

		// Clean up old entries periodically
		now := time.Now()
		if requests, exists := rl.ipRequests[ip]; exists {
			var validRequests []time.Time
			for _, timestamp := range requests {
				if now.Sub(timestamp) <= rl.windowDuration {
					validRequests = append(validRequests, timestamp)
				}
			}
			rl.ipRequests[ip] = validRequests
		}

		// Check rate limit
		requests := rl.ipRequests[ip]
		if len(requests) >= rl.maxRequests {
			rl.mutex.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"Rate limit exceeded. Please try again later."}`))
			return
		}

		// Add this request to the tracker
		rl.ipRequests[ip] = append(requests, now)
		rl.mutex.Unlock()

		// If rate limit is not exceeded, proceed to the next handler
		next.ServeHTTP(w, r)
	})
}
