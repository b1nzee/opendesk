package database

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func setupTestDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if os.Getenv("TEST_DATABASE_URL") == "" {
		if err := godotenv.Load("../../.env.test"); err != nil {
			t.Fatalf("Failed to load test environment: %v", err)
		}
	}

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL must be configured")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("Invalid test database URL: %v", err)
	}

	if config.ConnConfig.Database != "opendesk_test" {
		t.Fatal("Integration tests must use the opendesk_test database")
	}

	if config.ConnConfig.Port != 5433 {
		t.Fatal("Integration tests must use port 5433")
	}

	validHosts := []string{"localhost", "127.0.0.1", "::1"}
	if !slices.Contains(validHosts, config.ConnConfig.Host) {
		t.Fatal("Integration tests must run on localhost")
	}

	pool, err := Connect(databaseURL)
	if err != nil {
		t.Fatalf("Connection to the test database failed: %v", err)
	}

	t.Cleanup(pool.Close)

	var databaseName string

	err = pool.QueryRow(
		context.Background(),
		"SELECT current_database()",
	).Scan(&databaseName)

	if err != nil {
		t.Fatalf("Failed to query the current database: %v", err)
	}

	if databaseName != "opendesk_test" {
		t.Fatalf("The database name must match 'opendesk_test', received: %v", databaseName)
	}

	var testEnvironment string

	err = pool.QueryRow(
		context.Background(),
		"SELECT current_setting('opendesk.test_environment', true);",
	).Scan(&testEnvironment)

	if err != nil {
		t.Fatalf("Failed to verify test environment: %v", err)
	}

	if testEnvironment != "true" {
		t.Fatal("Database is not configured as an OpenDesk test environment")
	}

	return pool
}
