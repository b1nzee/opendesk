package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/config"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/routes"
	"github.com/b1nzee/opendesk/backend/internal/setup"
)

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

		router := newRouter(routes.All(routes.Dependencies{
			Pool:      connPool,
			Installer: installer,
			AppOrigin: cfg.AppOrigin,
		})...)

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
