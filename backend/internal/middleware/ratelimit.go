package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type rateLimiter struct {
	mu       sync.Mutex
	requests map[string][]time.Time
}

var limiter = &rateLimiter{
	requests: make(map[string][]time.Time),
}

const (
	freeLimit = 10
	window    = time.Hour
)

func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value(UserIDKey).(string)
		subStatus, _ := r.Context().Value(SubStatusKey).(string)

		// Premium users bypass rate limiting
		if subStatus == "ACTIVE" || subStatus == "GRACE_PERIOD" {
			next.ServeHTTP(w, r)
			return
		}

		limiter.mu.Lock()
		now := time.Now()
		windowStart := now.Add(-window)

		// Clean old entries
		var recent []time.Time
		for _, t := range limiter.requests[userID] {
			if t.After(windowStart) {
				recent = append(recent, t)
			}
		}
		limiter.requests[userID] = recent

		if len(recent) >= freeLimit {
			limiter.mu.Unlock()
			retryAfter := recent[0].Add(window).Sub(now)
			w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
			http.Error(w, `{"error":"rate limit exceeded","message":"Search limit reached. Upgrade to Premium for unlimited searches."}`, http.StatusTooManyRequests)
			return
		}

		limiter.requests[userID] = append(limiter.requests[userID], now)
		limiter.mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
