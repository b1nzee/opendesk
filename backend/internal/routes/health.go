package routes

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func Health() RegisterFunc {
	return func(router chi.Router) {
		healthHandler := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			response := HealthResponse{
				Status: "ok",
			}

			if err := json.NewEncoder(w).Encode(response); err != nil {
				log.Printf("Failed to encode health response: %v", err)
			}
		}

		router.Get("/api/v1/health", healthHandler)
		router.Get("/health", healthHandler)
	}
}
