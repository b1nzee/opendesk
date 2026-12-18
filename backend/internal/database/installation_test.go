package database

import (
	"context"
	"testing"

	db "github.com/b1nzee/opendesk/backend/db/generated"
)

func TestSetRegistrationEnabled(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	queries := db.New(pool).WithTx(tx)

	installationA, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation A state: %v", err)
	}

	if installationA.RegistrationEnabled {
		t.Fatalf("Expected registration A to be disabled")
	}

	resultA, err := queries.SetRegistrationEnabled(ctx, true)

	if err != nil {
		t.Fatalf("Failed to enable registrations (A): %v", err)
	}

	if resultA.ID != 1 {
		t.Fatalf("Expected installation ID to be 1 (A), received: %d", resultA.ID)
	}

	if !resultA.RegistrationEnabled {
		t.Fatalf("Expected registration A to be enabled")
	}

	installationB, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation B state: %v", err)
	}

	if !installationB.RegistrationEnabled {
		t.Fatalf("Expected registration B to be enabled")
	}

	if installationB.ID != 1 {
		t.Fatalf("Expected installation ID to be 1 (B), received: %d", installationB.ID)
	}

	resultB, err := queries.SetRegistrationEnabled(ctx, false)

	if err != nil {
		t.Fatalf("Failed to disable registrations (B): %v", err)
	}

	if resultB.ID != 1 {
		t.Fatalf("Expected installation ID to be 1 (B), received: %d", resultB.ID)
	}

	if resultB.RegistrationEnabled {
		t.Fatalf("Expected registration B to be disabled")
	}

	installationC, err := queries.GetInstallationState(ctx)
	if err != nil {
		t.Fatalf("Failed to retrieve installation state after disabling registration: %v", err)
	}

	if installationC.ID != 1 {
		t.Fatalf("Expected installation ID 1, got %d", installationC.ID)
	}

	if installationC.RegistrationEnabled {
		t.Fatal("Expected registration to remain disabled after reading it back")
	}
}

func TestGetInstallationState(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	queries := db.New(pool).WithTx(tx)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.ID != 1 {
		t.Fatalf("Expected installation ID to be 1, received: %d", installation.ID)
	}

	if installation.OwnerID.Valid {
		t.Fatalf("Expected no owner ID to be present")
	}

	if installation.CompletedAt.Valid {
		t.Fatalf("Expected installation to be incomplete")
	}

	if installation.RegistrationEnabled {
		t.Fatalf("Expected registration to be disabled")
	}
}
