//go:build integration

package setup_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/b1nzee/opendesk/backend/internal/testutil"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestIssueSetupTokenRollback(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	_, err := pool.Exec(
		ctx,
		"ALTER TABLE instance_state ADD CONSTRAINT test_reject_setup_token CHECK (setup_hash IS NULL)",
	)

	if err != nil {
		t.Fatalf("Failed to add constraint to instance_state: %v", err)
	}

	issued, err := service.IssueSetupToken(ctx)

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("Expected a PostgreSQL error, got: %v", err)
	}

	if pgErr.Code != "23514" {
		t.Errorf(
			"Expected check constraint violation (23514), got: %s",
			pgErr.Code,
		)
	}

	if pgErr.ConstraintName != "test_reject_setup_token" {
		t.Errorf("constraint name doesn't match 'test_reject_setup_token', received: %v", pgErr.ConstraintName)
	}

	if issued.Token != "" {
		t.Fatal("Expected an empty token")
	}

	if !issued.ExpiresAt.IsZero() {
		t.Fatalf("Expected an empty expiry, got %v", issued.ExpiresAt)
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.OwnerID.Valid {
		t.Fatal("Expected installation owner ID to be invalid")
	}

	if installation.CompletedAt.Valid {
		t.Fatal("Expected installation completion timestamp to be invalid")
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected installation registration to be disabled")
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if credentials.SetupHash != nil {
		t.Fatalf("Expected setup has to be empty, got %v", credentials.SetupHash)
	}

	if credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiry timestamp to be invalid")
	}

	var userCount int64

	err = pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM users",
	).Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get a total user count from the database: %v", err)
	}

	if userCount != 0 {
		t.Fatalf("Expected no users to exist, got %d", userCount)
	}
}

func TestIssueSetupTokenAlreadyInstalled(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	request := setup.InstallationRequest{
		SetupToken:  issued.Token,
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	err = service.Install(ctx, request)

	if err != nil {
		t.Fatalf("Failed to perform installation: %v", err)
	}

	initialState, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get initial installation state: %v", err)
	}

	secondIssued, err := service.IssueSetupToken(ctx)

	if !errors.Is(err, setup.ErrAlreadyInstalled) {
		t.Fatalf("Expected ErrAlreadyInstalled, got %v", err)
	}

	if secondIssued.Token != "" {
		t.Fatal("Expected no token to be issued")
	}

	if !secondIssued.ExpiresAt.IsZero() {
		t.Fatal("Expected an empty expiration timestamp")
	}

	freshState, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get fresh installation state: %v", err)
	}

	if !initialState.OwnerID.Valid {
		t.Fatal("Expected initial installation owner ID to be valid")
	}

	if !freshState.OwnerID.Valid {
		t.Fatal("Expected fresh installation owner ID to be valid")
	}

	if freshState.OwnerID != initialState.OwnerID {
		t.Fatal("Expected fresh installation owner ID to match initial installation owner ID")
	}

	if !initialState.CompletedAt.Valid {
		t.Fatal("Expected initial completion timestamp to be valid")
	}

	if !freshState.CompletedAt.Valid {
		t.Fatal("Expected fresh completion timestamp to be valid")
	}

	if !initialState.CompletedAt.Time.Equal(freshState.CompletedAt.Time) {
		t.Fatal("Expected fresh completion timestamp to match initial completion timestamp")
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if credentials.SetupHash != nil {
		t.Fatalf("Expected setup hash to be empty, got %v", credentials.SetupHash)
	}

	if credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiry to be invalid")
	}

	var userCount int64

	err = pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM users",
	).Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get a total user count from the database: %v", err)
	}

	if userCount != 1 {
		t.Fatalf("Expected only 1 user to exist, got %d", userCount)
	}
}

func TestIssueSetupTokenReplacement(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	issuedA, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token A: %v", err)
	}

	issuedB, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token B: %v", err)
	}

	if issuedA.Token == issuedB.Token {
		t.Fatal("Token A is the same as token B")
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	hashedTokenA := setup.HashSetupToken(issuedA.Token)
	hashedTokenB := setup.HashSetupToken(issuedB.Token)

	if bytes.Equal(credentials.SetupHash, hashedTokenA[:]) {
		t.Fatal("Expected stored setup hash to not match token A")
	}

	if !bytes.Equal(credentials.SetupHash, hashedTokenB[:]) {
		t.Fatal("Expected stored setup hash to match token B")
	}

	if !credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected stored expiry time to be valid")
	}

	if !credentials.SetupExpiresAt.Time.Equal(issuedB.ExpiresAt) {
		t.Fatal("Expected stored expiry time to match issue B expiry time")
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.CompletedAt.Valid {
		t.Fatal("Expected installation completion timestamp to be invalid")
	}

	if installation.OwnerID.Valid {
		t.Fatal("Expected installation owner ID to be invalid")
	}

	validA := setup.ValidateSetupToken(
		issuedA.Token,
		credentials.SetupHash,
		credentials.SetupExpiresAt.Time,
		time.Now(),
	)

	if validA {
		t.Fatal("Expected token A to be invalid")
	}

	validB := setup.ValidateSetupToken(
		issuedB.Token,
		credentials.SetupHash,
		credentials.SetupExpiresAt.Time,
		time.Now(),
	)

	if !validB {
		t.Fatal("Expected token B to be valid")
	}
}

func TestIssueSetupTokenSuccess(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	before := time.Now()

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	if issued.Token == "" {
		t.Fatal("Issued setup token is empty")
	}

	decodedToken, err := base64.RawURLEncoding.DecodeString(issued.Token)

	if err != nil {
		t.Fatalf("Failed to decode issued token: %v", err)
	}

	if len(decodedToken) != 32 {
		t.Fatalf("Expected decoded token to be 32 bytes, got: %d", len(decodedToken))
	}

	after := time.Now()

	minimumExpiry := before.Add(setup.SetupTokenLifetime).Truncate(time.Microsecond)
	maximumExpiry := after.Add(setup.SetupTokenLifetime).Truncate(time.Microsecond)

	if issued.ExpiresAt.Before(minimumExpiry) {
		t.Fatalf("Issued expiry is before %v", minimumExpiry)
	}

	if issued.ExpiresAt.After(maximumExpiry) {
		t.Fatalf("Issued expiry is after %v", maximumExpiry)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	expectedHash := setup.HashSetupToken(issued.Token)

	if !bytes.Equal(credentials.SetupHash, expectedHash[:]) {
		t.Fatal("Expected stored setup hash to match the issued token hash")
	}

	if bytes.Equal(credentials.SetupHash, []byte(issued.Token)) {
		t.Fatal("Expected stored setup hash to differ from plaintext token")
	}

	if !credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected stored setup expiry to be valid")
	}

	if !credentials.SetupExpiresAt.Time.Equal(issued.ExpiresAt) {
		t.Fatalf("Expected stored expiry %v, got %v", issued.ExpiresAt, credentials.SetupExpiresAt.Time)
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.CompletedAt.Valid {
		t.Fatal("Expected installation to be incomplete")
	}

	if installation.OwnerID.Valid {
		t.Fatalf("Expected installation owner ID to be invalid, got %v", installation.OwnerID)
	}
}
