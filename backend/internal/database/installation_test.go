//go:build integration

package database

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestCannotGetSetupCredentialsAsAppRole(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	testCases := []struct {
		name  string
		query func(*db.Queries) error
	}{
		{
			name: "GetSetupCredentials",
			query: func(queries *db.Queries) error {
				_, err := queries.GetSetupCredentials(ctx)
				return err
			},
		},
		{
			name: "GetInstallationPreflight",
			query: func(queries *db.Queries) error {
				_, err := queries.GetInstallationPreflight(ctx)
				return err
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pool.Begin(ctx)

			if err != nil {
				t.Fatalf("Failed to begin transaction: %v", err)
			}

			t.Cleanup(func() {
				_ = tx.Rollback(ctx)
			})

			_, err = tx.Exec(ctx, "SET LOCAL ROLE opendesk_app")

			if err != nil {
				t.Fatalf("Failed to set local role: %v", err)
			}

			queries := db.New(pool).WithTx(tx)

			err = tc.query(queries)

			var pgErr *pgconn.PgError

			if !errors.As(err, &pgErr) {
				t.Fatalf("Expected a PostgreSQL error, got %v", err)
			}

			if pgErr.Code != "42501" {
				t.Fatalf(
					"Expected insufficient privilege (42501), got %s",
					pgErr.Code,
				)
			}
		})
	}
}

func TestGetInstallationStateAsAppRole(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)

	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	_, err = tx.Exec(ctx, "SET LOCAL ROLE opendesk_app")

	if err != nil {
		t.Fatalf("Failed to set local role: %v", err)
	}

	queries := db.New(pool).WithTx(tx)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.ID != 1 {
		t.Fatalf("Expected installation ID to be 1, got %d", installation.ID)
	}

	if installation.OwnerID.Valid {
		t.Fatal("Expected installation owner ID to be invalid")
	}

	if installation.CompletedAt.Valid {
		t.Fatal("Expected installation to be incomplete")
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected registration to be disabled")
	}
}

func TestCompleteInstallationClearsSetupToken(t *testing.T) {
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

	token, err := setup.GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token: %v", err)
	}

	hashed := setup.HashSetupToken(token)
	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	_, err = queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: hashed[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiry,
			Valid: true,
		},
	})

	if err != nil {
		t.Fatalf("Failed to store setup token: %v", err)
	}

	superAdministrator, err := queries.CreateSuperAdministrator(ctx, db.CreateSuperAdministratorParams{
		ID:           mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Username:     "testowner",
		Email:        "owner@example.com",
		DisplayName:  "Test Owner",
		PasswordHash: "test-hash-placeholder",
	})

	if err != nil {
		t.Fatalf("Failed to create Super Administrator: %v", err)
	}

	_, err = queries.CompleteInstallation(ctx, superAdministrator.ID)

	if err != nil {
		t.Fatalf("Failed to complete installation: %v", err)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if credentials.SetupHash != nil {
		t.Fatal("Expected setup hash to be cleared")
	}

	if credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiration to be cleared")
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to retrieve installation state: %v", err)
	}

	if installation.OwnerID != superAdministrator.ID {
		t.Fatal("Installation owner does not match the Super Administrator")
	}

	if !installation.CompletedAt.Valid {
		t.Fatal("Expected installation to be completed")
	}
}

func TestStoreSetupTokenReplacement(t *testing.T) {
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

	tokenA, err := setup.GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token A: %v", err)
	}

	hashedA := setup.HashSetupToken(tokenA)

	expiryA := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	_, err = queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: hashedA[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiryA,
			Valid: true,
		},
	})

	if err != nil {
		t.Fatalf("Failed to store setup token A: %v", err)
	}

	tokenB, err := setup.GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token B: %v", err)
	}

	hashedB := setup.HashSetupToken(tokenB)

	expiryB := expiryA.Add(2 * time.Hour)

	_, err = queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: hashedB[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiryB,
			Valid: true,
		},
	})

	if err != nil {
		t.Fatalf("Failed to store setup token B: %v", err)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if len(credentials.SetupHash) != 32 {
		t.Fatalf("Expected a 32-byte setup hash, got %d bytes", len(credentials.SetupHash))
	}

	var storedHash [32]byte
	copy(storedHash[:], credentials.SetupHash)

	if setup.VerifySetupToken(tokenA, storedHash) {
		t.Fatal("Expected replaced token A to be invalid")
	}

	if !setup.VerifySetupToken(tokenB, storedHash) {
		t.Fatalf("Expected replacement token B to be valid")
	}

	if !credentials.SetupExpiresAt.Valid {
		t.Fatalf("Expected a valid setup expiration timestamp")
	}

	if !credentials.SetupExpiresAt.Time.Equal(expiryB) {
		t.Fatalf("Expected replacement expiry %v, got %v", expiryB, credentials.SetupExpiresAt.Time)
	}
}

func TestGetSetupCredentials(t *testing.T) {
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

	token, err := setup.GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token: %v", err)
	}

	hashed := setup.HashSetupToken(token)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	_, err = queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: hashed[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiry,
			Valid: true,
		},
	})

	if err != nil {
		t.Fatalf("Failed to store setup token: %v", err)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if !bytes.Equal(credentials.SetupHash, hashed[:]) {
		t.Fatalf("Stored setup hash does not match the expected digest")
	}

	if !credentials.SetupExpiresAt.Valid {
		t.Fatalf("Expected a valid setup expiration timestamp")
	}

	if !credentials.SetupExpiresAt.Time.Equal(expiry) {
		t.Fatalf("Expected expiry %v, got %v", expiry, credentials.SetupExpiresAt.Time)
	}
}

func TestStoreSetupToken(t *testing.T) {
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

	token, err := setup.GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token: %v", err)
	}

	hashed := setup.HashSetupToken(token)
	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	result, err := queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: hashed[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiry,
			Valid: true,
		},
	})

	if err != nil {
		t.Fatalf("Failed to store setup token: %v", err)
	}

	if result.ID != 1 {
		t.Fatalf("Expected state ID to be 1, got: %d", result.ID)
	}

	if !result.SetupExpiresAt.Valid {
		t.Fatalf("Setup expiry timestamp is invalid")
	}

	if !result.SetupExpiresAt.Time.Equal(expiry) {
		t.Fatalf(
			"Setup expiry timestamp doesn't match. Expected: %v, got: %v",
			expiry,
			result.SetupExpiresAt.Time,
		)
	}
}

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
