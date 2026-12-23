package routes

import (
	"github.com/b1nzee/opendesk/backend/internal/instance"
	"github.com/go-chi/chi/v5"
)

func InstanceStatus(provider instance.StatusProvider) RegisterFunc {
	return func(router chi.Router) {
		if provider == nil {
			return
		}

		handler := instance.NewHandler(provider)

		router.Get("/api/v1/instance/status", handler.GetStatus)
	}
}
