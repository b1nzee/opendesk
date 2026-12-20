package testutil

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func SetupIsolatedTestDatabase(
	t *testing.T,
	connect func(string) (*pgxpool.Pool, error),
) *pgxpool.Pool {
	t.Helper()

	adminPool := SetupTestDatabase(t, connect)

	randomUUID, err := uuid.NewRandom()

	if err != nil {
		t.Fatalf("Failed to generate UUID: %v", err)
	}

	databaseName := "opendesk_test_" + strings.ReplaceAll(randomUUID.String(), "-", "")
	databaseIdentifier := pgx.Identifier{databaseName}.Sanitize()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err = adminPool.Exec(ctx, "CREATE DATABASE "+databaseIdentifier)

	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)

		defer cleanupCancel()

		_, err := adminPool.Exec(cleanupCtx, "DROP DATABASE "+databaseIdentifier)

		if err != nil {
			t.Errorf("Failed to drop test database: %v", err)
		}
	})

	config := adminPool.Config()
	config.ConnConfig.Database = databaseName

	_, err = adminPool.Exec(
		ctx,
		"ALTER DATABASE "+databaseIdentifier+" SET opendesk.test_environment = 'true'",
	)

	if err != nil {
		t.Fatalf("Failed to set test environment: %v", err)
	}

	isolatedPool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		t.Fatalf("Failed to create isolated pool: %v", err)
	}

	t.Cleanup(isolatedPool.Close)

	err = isolatedPool.Ping(ctx)

	if err != nil {
		t.Fatalf("Failed to ping isolated pool: %v", err)
	}

	var queriedDatabaseName string

	err = isolatedPool.QueryRow(
		ctx,
		"SELECT current_database()",
	).Scan(&queriedDatabaseName)

	if err != nil {
		t.Fatalf("Failed to query the current database: %v", err)
	}

	if databaseName != queriedDatabaseName {
		t.Fatalf("The database name must match '%v', received: %v", databaseName, queriedDatabaseName)
	}

	var testEnvironment string

	err = isolatedPool.QueryRow(
		ctx,
		"SELECT current_setting('opendesk.test_environment', true);",
	).Scan(&testEnvironment)

	if err != nil {
		t.Fatalf("Failed to verify test environment: %v", err)
	}

	if testEnvironment != "true" {
		t.Fatal("Database is not configured as an OpenDesk test environment")
	}

	migrationDB := stdlib.OpenDBFromPool(isolatedPool)
	defer migrationDB.Close()

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		migrationDB,
		os.DirFS("../../db/migrations"),
	)

	if err != nil {
		t.Fatalf("Failed to create a goose provider: %v", err)
	}

	_, err = provider.Up(ctx)

	if err != nil {
		t.Fatalf("Failed to apply pending migrations: %v", err)
	}

	grantsSQL, err := os.ReadFile(
		"../../../deploy/development/postgres/grants.sql",
	)

	if err != nil {
		t.Fatalf("Failed to read grants.sql file: %v", err)
	}

	grantsString := string(grantsSQL)

	_, err = isolatedPool.Exec(ctx, grantsString)

	if err != nil {
		t.Fatalf("Failed to execute grants SQL: %v", err)
	}

	return isolatedPool
}

func SetupTestDatabase(
	t *testing.T,
	connect func(string) (*pgxpool.Pool, error),
) *pgxpool.Pool {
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

	pool, err := connect(databaseURL)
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
