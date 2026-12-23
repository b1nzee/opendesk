package routes

import (
	"time"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"
)

func Setup(installer setup.Installer, appOrigin string) RegisterFunc {
	return func(router chi.Router) {
		if installer == nil {
			return
		}

		limiter := rate.NewLimiter(rate.Every(12*time.Second), 5)
		handler := setup.NewHandler(installer)

		router.With(
			httpapi.RequireOrigin(appOrigin),
			httpapi.RateLimit(limiter),
		).Post("/api/v1/setup", handler.Install)
	}
}
