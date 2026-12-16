package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/b1nzee/opendesk/backend/internal/config"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func newRouter() http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.Logger)

	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		response := HealthResponse{
			Status: "ok",
		}

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Failed to encode health response: %v", err)
		}
	}

	router.Get("/health", healthHandler)
	router.Get("/api/v1/health", healthHandler)

	return router
}

func main() {
	cfg, configErr := config.Load()
	if configErr != nil {
		log.Fatal("Failed to load configuration: ", configErr)
	}

	connPool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	log.Print("Successfully connected to PostgreSQL")

	defer connPool.Close()

	router := newRouter()

	serverErr := http.ListenAndServe(":8080", router)
	if serverErr != nil {
		log.Fatal("Error starting server:", serverErr)
	}
}
