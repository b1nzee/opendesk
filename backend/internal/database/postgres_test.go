package database

import (
	"context"
	"testing"
)

func TestPostgresConnection(t *testing.T) {
	setupTestDatabase(t)
}

func TestPostgresTransactionRollback(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	_, err = tx.Exec(ctx, `
			CREATE TABLE test_records (
				id SERIAL PRIMARY KEY,
				name TEXT NOT NULL
			)
		`)

	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	testName := "OpenDesk Test"

	_, err = tx.Exec(
		ctx,
		`INSERT INTO test_records (name) VALUES ($1)`,
		testName,
	)

	if err != nil {
		t.Fatalf("Failed to insert to test table: %v", err)
	}

	var recordName string

	err = tx.QueryRow(
		ctx,
		`SELECT name FROM test_records WHERE name = $1`,
		testName,
	).Scan(&recordName)

	if err != nil {
		t.Fatalf("Failed to retrieve record from test table: %v", err)
	}

	if recordName != testName {
		t.Errorf("the record name doesn't match the correct test name. received: %v, expected: %v", recordName, testName)
	}

	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("Failed to roll back transaction: %v", err)
	}

	var tableName *string

	err = pool.QueryRow(
		ctx,
		`SELECT to_regclass('public.test_records')`,
	).Scan(&tableName)

	if err != nil {
		t.Fatalf("Failed to check if the test table exists: %v", err)
	}

	if tableName != nil {
		t.Errorf("Expected test_records to be removed after rollback, but the table still exists")
	}
}
