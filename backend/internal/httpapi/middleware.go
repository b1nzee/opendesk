package httpapi

import (
	"net/http"

	"golang.org/x/time/rate"
)

func RequireOrigin(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origins := r.Header.Values("Origin")

			if allowedOrigin == "" ||
				len(origins) != 1 ||
				origins[0] != allowedOrigin {
				WriteError(
					w,
					http.StatusForbidden,
					"invalid_origin",
					"The request origin is not permitted.",
				)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RateLimit(limiter *rate.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow() {
				WriteError(
					w,
					http.StatusTooManyRequests,
					"rate_limit_exceeded",
					"Too many requests. Please try again later.",
				)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
