package middleware

import (
	"net/http"

	"golang.org/x/time/rate"
)

// AuthRateLimitConfig содержит лимиты для auth endpoints.
type AuthRateLimitConfig struct {
	LoginRPS    float64
	LoginBurst  int
	RegisterRPS float64
	RegisterBurst int
	RefreshRPS  float64
	RefreshBurst int
}

// DefaultAuthRateLimitConfig возвращает конфигурацию по умолчанию.
func DefaultAuthRateLimitConfig() AuthRateLimitConfig {
	return AuthRateLimitConfig{
		LoginRPS:      float64(5) / 60,  // 5 req/min
		LoginBurst:    5,
		RegisterRPS:   float64(3) / 60,  // 3 req/min
		RegisterBurst: 3,
		RefreshRPS:    float64(10) / 60, // 10 req/min
		RefreshBurst:  10,
	}
}

// AuthRateLimit создаёт rate limiter для конкретного auth endpoint.
func AuthRateLimit(rps float64, burst int) func(http.Handler) http.Handler {
	limiter := newIPRateLimiter(rate.Limit(rps), burst)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.getLimiter(clientIP(r)).Allow() {
				http.Error(w, http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
