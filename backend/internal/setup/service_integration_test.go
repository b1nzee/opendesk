//go:build integration

package setup_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/b1nzee/opendesk/backend/internal/testutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestInstallAsAppRoleDenied(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	config := pool.Config()
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE opendesk_app")
		return err
	}

	appPool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		t.Fatalf("Failed to create setup pool: %v", err)
	}

	t.Cleanup(appPool.Close)

	err = appPool.Ping(ctx)

	if err != nil {
		t.Fatalf("Failed to ping setup pool: %v", err)
	}

	var currentUser string

	err = appPool.QueryRow(ctx, "SELECT current_user").Scan(&currentUser)

	if err != nil {
		t.Fatalf("Failed to get current_user: %v", err)
	}

	if currentUser != "opendesk_app" {
		t.Fatalf("Expected current user to be opendesk_app, got %v", currentUser)
	}

	queries := db.New(pool)
	service := setup.NewService(appPool)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	request, hashedToken := prepareInstallationRequest(t, ctx, queries, expiry)

	err = service.Install(ctx, request)

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("Expected a PostgreSQL error, got: %v", err)
	}

	if pgErr.Code != "42501" {
		t.Errorf(
			"Expected insufficient privilege error (42501), got: %s",
			pgErr.Code,
		)
	}

	assertInstallationUnchanged(t, ctx, pool, hashedToken, expiry)
}

func TestInstallAsSetupRole(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	config := pool.Config()
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE opendesk_setup")
		return err
	}

	setupPool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		t.Fatalf("Failed to create setup pool: %v", err)
	}

	t.Cleanup(setupPool.Close)

	err = setupPool.Ping(ctx)

	if err != nil {
		t.Fatalf("Failed to ping setup pool: %v", err)
	}

	var currentUser string

	err = setupPool.QueryRow(ctx, "SELECT current_user").Scan(&currentUser)

	if err != nil {
		t.Fatalf("Failed to get current_user: %v", err)
	}

	if currentUser != "opendesk_setup" {
		t.Fatalf("Expected current user to be opendesk_setup, got %v", currentUser)
	}

	queries := db.New(pool)
	service := setup.NewService(setupPool)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	request, _ := prepareInstallationRequest(t, ctx, queries, expiry)

	err = service.Install(ctx, request)

	if err != nil {
		t.Fatalf("Failed to perform installation: %v", err)
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.ID != 1 {
		t.Fatalf("Expected installation state ID to be 1, got %d", installation.ID)
	}

	if !installation.OwnerID.Valid {
		t.Fatal("Expected installation state owner ID to be valid")
	}

	if !installation.CompletedAt.Valid {
		t.Fatal("Expected installation state completed timestamp to be valid")
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected installation state registration to be disabled")
	}

	owner, err := queries.GetUserByID(ctx, installation.OwnerID)

	if err != nil {
		t.Fatalf("Failed to get owner: %v", err)
	}

	if owner.ID != installation.OwnerID {
		t.Fatalf("Expected owner ID and installation owner ID to match. Got:  %v, expected %v", owner.ID, installation.OwnerID)
	}

	if owner.Username != request.Username {
		t.Fatalf("Expected owner username to be %v, got %v", request.Username, owner.Username)
	}

	if owner.Email != request.Email {
		t.Fatalf("Expected owner email to be %v, got %v", request.Email, owner.Email)
	}

	if owner.DisplayName != request.DisplayName {
		t.Fatalf("Expected owner display name to be %v, got %v", request.DisplayName, owner.DisplayName)
	}

	if owner.State != "active" {
		t.Fatalf("Expected owner state to be active, got %v", owner.State)
	}

	role, err := queries.GetRoleByKey(ctx, "super-administrator")

	if err != nil {
		t.Fatalf("Failed to get Super Administrator role: %v", err)
	}

	if owner.RoleID != role.ID {
		t.Fatalf("Expected owner to have Super Administrator role, got: %v", owner.RoleID)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if credentials.SetupHash != nil {
		t.Fatalf("Expected setup hash to have no value, got: %v", credentials.SetupHash)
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

func TestInstallConcurrency(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	queries := db.New(pool)
	service := setup.NewService(pool)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	request, _ := prepareInstallationRequest(t, ctx, queries, expiry)

	requestA := request

	requestB := request
	requestB.Username = "anotherowner"
	requestB.Email = "anotherowner@example.com"
	requestB.DisplayName = "Another Owner"

	type installationResult struct {
		request setup.InstallationRequest
		err     error
	}

	start := make(chan struct{})
	results := make(chan installationResult, 2)

	install := func(request setup.InstallationRequest) {
		<-start

		err := service.Install(ctx, request)

		results <- installationResult{
			request: request,
			err:     err,
		}
	}

	go install(requestA)
	go install(requestB)
	close(start)

	firstResult := <-results
	secondResult := <-results

	var successCount, alreadyInstalledCount int
	var successfulRequest setup.InstallationRequest

	for _, result := range []installationResult{firstResult, secondResult} {
		if result.err == nil {
			successCount++
			successfulRequest = result.request
		} else if errors.Is(result.err, setup.ErrAlreadyInstalled) {
			alreadyInstalledCount++
		} else {
			t.Fatalf("Expected ErrAlreadyInstalled, got %v", result.err)
		}
	}

	if successCount != 1 {
		t.Fatalf("Expected success count to be 1, got %d", successCount)
	}

	if alreadyInstalledCount != 1 {
		t.Fatalf("Expected already installed count to be 1, got %d", alreadyInstalledCount)
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if !installation.OwnerID.Valid {
		t.Fatal("Expected installation owner ID to be valid")
	}

	if !installation.CompletedAt.Valid {
		t.Fatal("Expected installation completed timestamp to be valid")
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected installation registration to be disabled")
	}

	owner, err := queries.GetUserByID(ctx, installation.OwnerID)

	if err != nil {
		t.Fatalf("Failed to get user by ID: %v", err)
	}

	if owner.Username != successfulRequest.Username {
		t.Fatalf("Expected username to be %v, got %v", successfulRequest.Username, owner.Username)
	}

	if owner.Email != successfulRequest.Email {
		t.Fatalf("Expected email to be %v, got %v", successfulRequest.Email, owner.Email)
	}

	if owner.DisplayName != successfulRequest.DisplayName {
		t.Fatalf("Expected display name to be %v, got %v", successfulRequest.DisplayName, owner.DisplayName)
	}

	if owner.State != "active" {
		t.Fatalf("Expected state to be active, got %v", owner.State)
	}

	role, err := queries.GetRoleByKey(ctx, "super-administrator")

	if err != nil {
		t.Fatalf("Failed to get role by key: %v", err)
	}

	if owner.RoleID != role.ID {
		t.Fatalf("Expected owner to have Super Administrator role, got %v", owner.RoleID)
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
}

func TestInstallRollback(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	request, hashedToken := prepareInstallationRequest(t, ctx, queries, expiry)

	_, err := pool.Exec(
		ctx,
		"ALTER TABLE instance_state ADD CONSTRAINT test_reject_installation_completion CHECK (completed_at IS NULL)",
	)

	if err != nil {
		t.Fatalf("Failed to add constraint to instance_state: %v", err)
	}

	err = service.Install(ctx, request)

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

	if pgErr.ConstraintName != "test_reject_installation_completion" {
		t.Errorf("constraint name doesn't match 'test_reject_installation_completion', received: %v", pgErr.ConstraintName)
	}

	assertInstallationUnchanged(t, ctx, pool, hashedToken, expiry)
}

func TestInstallAlreadyInstalled(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	request, _ := prepareInstallationRequest(t, ctx, queries, expiry)

	err := service.Install(ctx, request)

	if err != nil {
		t.Fatalf("Failed to perform installation: %v", err)
	}

	initialState, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if !initialState.OwnerID.Valid {
		t.Fatal("Expected initial state owner ID to be valid")
	}

	if !initialState.CompletedAt.Valid {
		t.Fatal("Expected initial state completed timestamp to be valid")
	}

	secondRequest := request
	secondRequest.Username = "anotherowner"
	secondRequest.Email = "anotherowner@example.com"
	secondRequest.DisplayName = "Another Owner"

	err = service.Install(ctx, secondRequest)

	if !errors.Is(err, setup.ErrAlreadyInstalled) {
		t.Fatalf("Expected ErrAlreadyInstalled, got %v", err)
	}

	finalState, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get final installation state: %v", err)
	}

	if finalState.OwnerID != initialState.OwnerID {
		t.Fatalf("Expected initial state owner ID to match final state owner ID, got %v", finalState.OwnerID)
	}

	if !finalState.CompletedAt.Valid {
		t.Fatal("Expected final state completed timestamp to be valid")
	}

	if !finalState.CompletedAt.Time.Equal(initialState.CompletedAt.Time) {
		t.Fatalf("Expected initial state completed timestamp to match final state timestamp, got %v", finalState.CompletedAt.Time)
	}

	if finalState.RegistrationEnabled {
		t.Fatal("Expected final state registration to be disabled")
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

	owner, err := queries.GetUserByID(ctx, finalState.OwnerID)

	if err != nil {
		t.Fatalf("Failed to get user by ID: %v", err)
	}

	if owner.Username != request.Username {
		t.Fatalf("Expected username to be %v, got %v", request.Username, owner.Username)
	}

	if owner.Email != request.Email {
		t.Fatalf("Expected email to be %v, got %v", request.Email, owner.Email)
	}

	if owner.DisplayName != request.DisplayName {
		t.Fatalf("Expected display name to be %v, got %v", request.DisplayName, owner.DisplayName)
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
}

func TestInstallInvalidRequest(t *testing.T) {
	testCases := []struct {
		name   string
		modify func(*setup.InstallationRequest)
	}{
		{
			name: "Invalid username",
			modify: func(request *setup.InstallationRequest) {
				request.Username = "ab"
			},
		},
		{
			name: "Invalid email",
			modify: func(request *setup.InstallationRequest) {
				request.Email = "owner@example"
			},
		},
		{
			name: "Invalid display name",
			modify: func(request *setup.InstallationRequest) {
				request.DisplayName = ""
			},
		},
		{
			name: "Invalid password",
			modify: func(request *setup.InstallationRequest) {
				request.Password = "weak"
			},
		},
	}

	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

			request, hashedToken := prepareInstallationRequest(t, ctx, queries, expiry)
			tc.modify(&request)

			err := service.Install(ctx, request)

			if !errors.Is(err, setup.ErrInvalidInstallationRequest) {
				t.Fatalf("Expected ErrInvalidInstallationRequest, got %v", err)
			}

			assertInstallationUnchanged(t, ctx, pool, hashedToken, expiry)
		})
	}
}

func TestInstallExpiredToken(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	expiry := time.Now().Add(-time.Hour).Truncate(time.Microsecond)

	request, hashedToken := prepareInstallationRequest(t, ctx, queries, expiry)

	err := service.Install(ctx, request)

	if !errors.Is(err, setup.ErrInvalidSetupToken) {
		t.Fatalf("Expected ErrInvalidSetupToken, got %v", err)
	}

	assertInstallationUnchanged(t, ctx, pool, hashedToken, expiry)
}

func TestInstallInvalidToken(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	request, hashedToken := prepareInstallationRequest(t, ctx, queries, expiry)
	request.SetupToken += "a"

	err := service.Install(ctx, request)

	if !errors.Is(err, setup.ErrInvalidSetupToken) {
		t.Fatalf("Expected ErrInvalidSetupToken, got %v", err)
	}

	assertInstallationUnchanged(t, ctx, pool, hashedToken, expiry)
}

func TestInstallSuccess(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	queries := db.New(pool)
	service := setup.NewService(pool)

	expiry := time.Now().Add(time.Hour).Truncate(time.Microsecond)

	request, _ := prepareInstallationRequest(t, ctx, queries, expiry)

	err := service.Install(ctx, request)

	if err != nil {
		t.Fatalf("Failed to perform installation: %v", err)
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.ID != 1 {
		t.Fatalf("Expected installation state ID to be 1, got %d", installation.ID)
	}

	if !installation.OwnerID.Valid {
		t.Fatal("Expected installation state owner ID to be valid")
	}

	if !installation.CompletedAt.Valid {
		t.Fatal("Expected installation state completed timestamp to be valid")
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected installation state registration to be disabled")
	}

	owner, err := queries.GetUserByID(ctx, installation.OwnerID)

	if err != nil {
		t.Fatalf("Failed to get owner: %v", err)
	}

	if owner.ID != installation.OwnerID {
		t.Fatalf("Expected owner ID and installation owner ID to match. Got:  %v, expected %v", owner.ID, installation.OwnerID)
	}

	if owner.Username != request.Username {
		t.Fatalf("Expected owner username to be %v, got %v", request.Username, owner.Username)
	}

	if owner.Email != request.Email {
		t.Fatalf("Expected owner email to be %v, got %v", request.Email, owner.Email)
	}

	if owner.DisplayName != request.DisplayName {
		t.Fatalf("Expected owner display name to be %v, got %v", request.DisplayName, owner.DisplayName)
	}

	if owner.State != "active" {
		t.Fatalf("Expected owner state to be active, got %v", owner.State)
	}

	role, err := queries.GetRoleByKey(ctx, "super-administrator")

	if err != nil {
		t.Fatalf("Failed to get Super Administrator role: %v", err)
	}

	if owner.RoleID != role.ID {
		t.Fatalf("Expected owner to have Super Administrator role, got: %v", owner.RoleID)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if credentials.SetupHash != nil {
		t.Fatalf("Expected setup hash to have no value, got: %v", credentials.SetupHash)
	}

	if credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiry to be invalid")
	}

	var storedPasswordHash string

	err = pool.QueryRow(
		ctx,
		"SELECT password_hash FROM users WHERE id = $1",
		owner.ID,
	).Scan(&storedPasswordHash)

	if err != nil {
		t.Fatalf("Failed to get password hash from the database: %v", err)
	}

	if storedPasswordHash == "" {
		t.Fatal("Expected the stored password hash to have a value")
	}

	if storedPasswordHash == request.Password {
		t.Fatal("Expected the stored password hash to differ from the request password")
	}

	passwordValid, err := auth.VerifyPassword(request.Password, storedPasswordHash)

	if err != nil {
		t.Fatalf("Failed to verify the request password with the stored password hash: %v", err)
	}

	if !passwordValid {
		t.Fatal("Expected the verified password to be valid")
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

func prepareInstallationRequest(
	t *testing.T,
	ctx context.Context,
	queries *db.Queries,
	expiry time.Time,
) (setup.InstallationRequest, [32]byte) {
	t.Helper()

	token, err := setup.GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate a setup token: %v", err)
	}

	hashedToken := setup.HashSetupToken(token)

	_, err = queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: hashedToken[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiry,
			Valid: true,
		},
	})

	if err != nil {
		t.Fatalf("Failed to store setup token: %v", err)
	}

	request := setup.InstallationRequest{
		SetupToken:  token,
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	return request, hashedToken
}

func assertInstallationUnchanged(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	expectedHash [32]byte,
	expectedExpiry time.Time,
) {
	t.Helper()

	queries := db.New(pool)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.OwnerID.Valid {
		t.Fatalf("Expected installation state owner ID to be invalid, got %v", installation.OwnerID)
	}

	if installation.CompletedAt.Valid {
		t.Fatalf("Expected installation state completed timestamp to be invalid, got %v", installation.CompletedAt.Time)
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected installation state registration to be disabled")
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

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if !bytes.Equal(credentials.SetupHash, expectedHash[:]) {
		t.Fatal("Expected setup hash to remain unchanged")
	}

	if !credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiry to be valid")
	}

	if !credentials.SetupExpiresAt.Time.Equal(expectedExpiry) {
		t.Fatalf("Expected setup expiry to match %v, got %v", expectedExpiry, credentials.SetupExpiresAt.Time)
	}
}
