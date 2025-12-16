package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"goshield/internal/limiter"
)

// RateLimitMiddleware enforces rate limits
func RateLimitMiddleware(l *limiter.TokenBucketLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract IP
			ip := r.RemoteAddr
			// Handle proxies (X-Forwarded-For) if necessary, but RemoteAddr is safer for this demo
			// If behind a load balancer, we'd need to parse headers.
			// Format is usually "ip:port", strip port
			if idx := strings.LastIndex(ip, ":"); idx != -1 {
				ip = ip[:idx]
			}
			// If empty (e.g. test), fallback?
			if ip == "" {
				ip = "unknown"
			}

			// Key for rate limiting
			key := "rate_limit_demo:" + ip

			allowed, remaining, err := l.Allow(r.Context(), key)
			if err != nil {
				// Fail open or closed? Closed for security usually, but maybe open for availability.
				// Let's log error and fail open for now or 500? Use 500 for safety.
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				fmt.Printf("Redis Error: %v\n", err)
				return
			}

			// Set headers
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%.2f", remaining))

			if !allowed {
				w.Header().Set("Retry-After", "60") // Simple retry after
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)

				// Red Log for Blocked
				fmt.Printf("\033[31mBLOCKED [%s]\033[0m\n", ip)
				return
			}

			// Green Log for Allowed
			fmt.Printf("\033[32mAllowed request [%s]\033[0m\n", ip)

			next.ServeHTTP(w, r)
		})
	}
}
