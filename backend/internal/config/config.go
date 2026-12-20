package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL      string
	SetupDatabaseURL string
	AppOrigin        string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file loaded; using existing environment variables")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	setupDatabaseURL := os.Getenv("SETUP_DATABASE_URL")

	appOrigin := os.Getenv("APP_ORIGIN")

	if err := validateAppOrigin(appOrigin); err != nil {
		return nil, err
	}

	return &Config{
		DatabaseURL:      databaseURL,
		SetupDatabaseURL: setupDatabaseURL,
		AppOrigin:        appOrigin,
	}, nil
}

func validateAppOrigin(origin string) error {
	if origin == "" {
		return nil
	}

	parsedOrigin, err := url.Parse(origin)

	if err != nil {
		return fmt.Errorf("APP_ORIGIN is invalid")
	}

	if parsedOrigin.Scheme != "http" && parsedOrigin.Scheme != "https" {
		return fmt.Errorf("APP_ORIGIN scheme isn't http or https")
	}

	if parsedOrigin.Hostname() == "" {
		return fmt.Errorf("APP_ORIGIN has no valid hostname")
	}

	if parsedOrigin.RawQuery != "" || parsedOrigin.ForceQuery {
		return fmt.Errorf("APP_ORIGIN must not contain query parameters")
	}

	if parsedOrigin.Path != "" {
		return fmt.Errorf("APP_ORIGIN must not contain a path")
	}

	if parsedOrigin.User != nil {
		return fmt.Errorf("APP_ORIGIN must not contain credentials")
	}

	if strings.Contains(origin, "#") {
		return fmt.Errorf("APP_ORIGIN must not contain a fragment")
	}

	return nil
}
