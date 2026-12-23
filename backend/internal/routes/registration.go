package routes

import (
	"time"

	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/httpapi"
	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"
)

func Registration(registrar auth.Registrar, appOrigin string) RegisterFunc {
	return func(router chi.Router) {
		if registrar == nil {
			return
		}

		limiter := rate.NewLimiter(rate.Every(12*time.Second), 5)
		handler := auth.NewRegistrationHandler(registrar)

		router.With(
			httpapi.RequireOrigin(appOrigin),
			httpapi.RateLimit(limiter),
		).Post("/api/v1/auth/register", handler.Register)
	}
}
