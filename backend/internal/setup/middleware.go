package setup

import (
	"net/http"

	"golang.org/x/time/rate"
)

func invalidOriginError(w http.ResponseWriter) {
	writeError(
		w,
		http.StatusForbidden,
		"invalid_origin",
		"The request origin is not permitted.",
	)
}

func RequireSetupOrigin(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origins := r.Header.Values("Origin")

			if allowedOrigin == "" || len(origins) != 1 || origins[0] != allowedOrigin {
				invalidOriginError(w)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RateLimiterSetup(limiter *rate.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow() {
				writeError(
					w,
					http.StatusTooManyRequests,
					"rate_limit_exceeded",
					"Too many installation requests. Please try again later.",
				)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
