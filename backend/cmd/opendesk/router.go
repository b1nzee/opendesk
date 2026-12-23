package main

import (
	"net/http"

	"github.com/b1nzee/opendesk/backend/internal/routes"
	"github.com/go-chi/chi/v5"
)

func newRouter(registrars ...routes.RegisterFunc) http.Handler {
	router := chi.NewRouter()

	router.Use(requestLogger)

	for _, register := range registrars {
		register(router)
	}

	return router
}
