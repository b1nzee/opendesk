package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func testRouter(registrars ...RegisterFunc) http.Handler {
	router := chi.NewRouter()

	for _, register := range registrars {
		register(router)
	}

	return router
}
