package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/config"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/httpapi"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func newRouter(
	installer setup.Installer,
	registrar auth.Registrar,
	appOrigin string,
) http.Handler {
	router := chi.NewRouter()
	router.Use(requestLogger)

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

	if installer != nil {
		limiter := rate.NewLimiter(rate.Every(12*time.Second), 5)
		handler := setup.NewHandler(installer)

		router.With(
			httpapi.RequireOrigin(appOrigin),
			httpapi.RateLimit(limiter),
		).Post("/api/v1/setup", handler.Install)
	}

	if registrar != nil {
		limiter := rate.NewLimiter(rate.Every(12*time.Second), 5)
		handler := auth.NewRegistrationHandler(registrar)

		router.With(
			httpapi.RequireOrigin(appOrigin),
			httpapi.RateLimit(limiter),
		).Post("/api/v1/auth/register", handler.Register)
	}

	return router
}

func main() {
	cfg, configErr := config.Load()
	if configErr != nil {
		log.Fatal("Failed to load configuration: ", configErr)
	}

	args := os.Args[1:]

	if len(args) == 0 {
		connPool, err := database.Connect(cfg.DatabaseURL)
		if err != nil {
			log.Fatal("Failed to connect to application database. Check database configuration and connectivity.")
		}

		log.Print("Successfully connected to PostgreSQL")

		defer connPool.Close()

		queries := db.New(connPool)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		var currentUser string

		err = connPool.QueryRow(
			ctx,
			"SELECT current_user",
		).Scan(&currentUser)

		if err != nil {
			log.Fatal("Failed to verify database user")
		}

		if currentUser != "opendesk_app" {
			log.Fatalf("Database user must be 'opendesk_app', got %v", currentUser)
		}

		installation, err := queries.GetInstallationState(ctx)
		cancel()

		if err != nil {
			log.Fatalf("Failed to get installation state: %v", err)
		}

		if cfg.AppOrigin == "" {
			log.Fatal("APP_ORIGIN must be defined")
		}

		var installer setup.Installer

		if !installation.CompletedAt.Valid {
			if cfg.SetupDatabaseURL == "" {
				log.Fatal("SETUP_DATABASE_URL must be defined")
			}

			setupPool, err := database.Connect(cfg.SetupDatabaseURL)

			if err != nil {
				log.Fatal("Failed to connect to setup database, check your credentials")
			}

			appConnConfig := connPool.Config().ConnConfig
			setupConnConfig := setupPool.Config().ConnConfig

			if (appConnConfig.Host != setupConnConfig.Host) || (appConnConfig.Port != setupConnConfig.Port) || (appConnConfig.Database != setupConnConfig.Database) {
				log.Fatal("Application and setup database connections must target the same database")
			}

			defer setupPool.Close()

			var currentUser string

			setupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

			err = setupPool.QueryRow(
				setupCtx,
				"SELECT current_user",
			).Scan(&currentUser)
			cancel()

			if err != nil {
				log.Fatal("Failed to verify setup database user")
			}

			if currentUser != "opendesk_setup" {
				log.Fatalf("Setup database user must be 'opendesk_setup', got %v", currentUser)
			}

			installer = setup.NewService(setupPool)
		}

		registrar := auth.NewRegistrationService(connPool)
		router := newRouter(installer, registrar, cfg.AppOrigin)

		server := &http.Server{
			Addr:              ":8080",
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      60 * time.Second,
			IdleTimeout:       60 * time.Second,
			MaxHeaderBytes:    16 * 1024,
		}

		serverErr := server.ListenAndServe()

		if serverErr != nil {
			log.Fatal("Error starting server:", serverErr)
		}
	} else if len(args) == 1 && args[0] == "setup-token" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

		err := runSetupToken(ctx, cfg, os.Stdout)
		cancel()

		if errors.Is(err, setup.ErrAlreadyInstalled) {
			log.Fatal("OpenDesk is already installed")
		}

		if err != nil {
			log.Fatal("Failed to issue setup token. Check setup database configuration and connectivity.")
		}
	} else {
		log.Fatal("Unknown command. Usage: opendesk [setup-token]")
	}
}
