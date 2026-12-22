//go:build integration

package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/b1nzee/opendesk/backend/internal/testutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRegisterCustomerStateGuard(t *testing.T) {
	testCases := []struct {
		name                string
		installed           bool
		registrationEnabled bool
		expected            error
		expectedUserCount   int
	}{
		{
			name:              "Installation incomplete",
			expected:          pgx.ErrNoRows,
			expectedUserCount: 0,
		},
		{
			name:              "Registration disabled",
			installed:         true,
			expected:          pgx.ErrNoRows,
			expectedUserCount: 1,
		},
		{
			name:                "Registration permitted",
			installed:           true,
			registrationEnabled: true,
			expected:            nil,
			expectedUserCount:   2,
		},
		{
			name:                "Registration enabled before installation",
			installed:           false,
			registrationEnabled: true,
			expected:            pgx.ErrNoRows,
			expectedUserCount:   0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			if tc.installed {
				prepareInstalledInstance(t, ctx, pool, tc.registrationEnabled)
			} else if tc.registrationEnabled {
				_, err := db.New(pool).SetRegistrationEnabled(ctx, true)

				if err != nil {
					t.Fatalf("Failed to enable registration: %v", err)
				}
			}

			appPool := createAppPool(t, ctx, pool)
			queries := db.New(appPool)

			customerID, err := uuid.NewRandom()

			if err != nil {
				t.Fatalf("Failed to generate UUID: %v", err)
			}

			customerUUID := pgtype.UUID{
				Bytes: customerID,
				Valid: true,
			}

			passwordHash, err := auth.HashPassword("SecurePassword123")

			if err != nil {
				t.Fatalf("Failed to hash password: %v", err)
			}

			_, err = queries.RegisterCustomer(ctx, db.RegisterCustomerParams{
				ID:           customerUUID,
				Username:     "testcustomer",
				Email:        "customer@example.com",
				DisplayName:  "Test Customer",
				PasswordHash: passwordHash,
			})

			if !errors.Is(err, tc.expected) {
				t.Fatalf("Expected error %v, got %v", tc.expected, err)
			}

			var userCount int

			err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

			if err != nil {
				t.Fatalf("Failed to get user count: %v", err)
			}

			if userCount != tc.expectedUserCount {
				t.Fatalf("Expected user count to be %d, got %d", tc.expectedUserCount, userCount)
			}
		})
	}
}

func TestRegisterConcurrency(t *testing.T) {
	testCases := []struct {
		name     string
		modify   func(*auth.RegistrationRequest)
		expected error
	}{
		{
			name: "Concurrent duplicate username",
			modify: func(request *auth.RegistrationRequest) {
				request.Username = "testcustomer"
			},
			expected: auth.ErrUsernameTaken,
		},
		{
			name: "Concurrent duplicate email",
			modify: func(request *auth.RegistrationRequest) {
				request.Email = "customer@example.com"
			},
			expected: auth.ErrEmailTaken,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			prepareInstalledInstance(t, ctx, pool, true)

			appPool := createAppPool(t, ctx, pool)
			service := auth.NewRegistrationService(appPool)

			requestA := auth.RegistrationRequest{
				Username:    "testcustomer",
				Email:       "customer@example.com",
				DisplayName: "Test Customer",
				Password:    "SecurePassword123",
			}

			requestB := auth.RegistrationRequest{
				Username:    "anothercustomer",
				Email:       "another@example.com",
				DisplayName: "Another Customer",
				Password:    "AnotherPassword123",
			}

			tc.modify(&requestB)

			type registrationResult struct {
				request auth.RegistrationRequest
				err     error
			}

			start := make(chan struct{})
			results := make(chan registrationResult, 2)

			register := func(request auth.RegistrationRequest) {
				<-start

				results <- registrationResult{
					request: request,
					err:     service.Register(ctx, request),
				}
			}

			go register(requestA)
			go register(requestB)

			close(start)

			firstResult := <-results
			secondResult := <-results

			var successCount, duplicateCount int
			var successfulRequest auth.RegistrationRequest

			for _, result := range []registrationResult{firstResult, secondResult} {
				if result.err == nil {
					successCount++
					successfulRequest = result.request
				} else if errors.Is(result.err, tc.expected) {
					duplicateCount++
				} else {
					t.Fatalf("Expected error %v, got %v", tc.expected, result.err)
				}
			}

			if successCount != 1 {
				t.Fatalf("Expected exactly 1 successful registration, got %d", successCount)
			}

			if duplicateCount != 1 {
				t.Fatalf("Expected exactly 1 duplicate registration, got %d", duplicateCount)
			}

			var userCount int

			err := pool.QueryRow(
				ctx,
				"SELECT COUNT(*) FROM users",
			).Scan(&userCount)

			if err != nil {
				t.Fatalf("Failed to get user count: %v", err)
			}

			if userCount != 2 {
				t.Fatalf("Expected exactly 2 users, got %d", userCount)
			}

			queries := db.New(pool)

			customer, err := queries.GetUserByUsername(
				ctx,
				successfulRequest.Username,
			)

			if err != nil {
				t.Fatalf("Failed to retrieve successful customer: %v", err)
			}

			if !customer.ID.Valid {
				t.Fatal("Expected customer ID to be valid")
			}

			if customer.Username != successfulRequest.Username {
				t.Fatalf(
					"Expected username %q, got %q",
					successfulRequest.Username,
					customer.Username,
				)
			}

			if customer.Email != successfulRequest.Email {
				t.Fatalf(
					"Expected email %q, got %q",
					successfulRequest.Email,
					customer.Email,
				)
			}

			if customer.DisplayName != successfulRequest.DisplayName {
				t.Fatalf(
					"Expected display name %q, got %q",
					successfulRequest.DisplayName,
					customer.DisplayName,
				)
			}

			role, err := queries.GetRoleByKey(ctx, "customer")

			if err != nil {
				t.Fatalf("Failed to get Customer role: %v", err)
			}

			if customer.RoleID != role.ID {
				t.Fatalf("Expected customer to have Customer role, got %v", customer.RoleID)
			}

			if customer.State != "active" {
				t.Fatalf("Expected customer state to be active, got %v", customer.State)
			}

			if customer.VerifiedAt.Valid {
				t.Fatal("Expected customer to be unverified")
			}

			var passwordHash string

			err = pool.QueryRow(
				ctx,
				"SELECT password_hash FROM users WHERE id = $1",
				customer.ID,
			).Scan(&passwordHash)

			if err != nil {
				t.Fatalf("Failed to retrieve customer password hash: %v", err)
			}

			valid, err := auth.VerifyPassword(
				successfulRequest.Password,
				passwordHash,
			)

			if err != nil {
				t.Fatalf("Failed to verify customer password: %v", err)
			}

			if !valid {
				t.Fatal("Expected stored password hash to match the successful request")
			}
		})
	}
}

func TestRegisterDuplicateAccount(t *testing.T) {
	testCases := []struct {
		name     string
		modify   func(*auth.RegistrationRequest)
		expected error
	}{
		{
			name: "Duplicate username",
			modify: func(request *auth.RegistrationRequest) {
				request.Username = "testcustomer"
			},
			expected: auth.ErrUsernameTaken,
		},
		{
			name: "Duplicate email",
			modify: func(request *auth.RegistrationRequest) {
				request.Email = "customer@example.com"
			},
			expected: auth.ErrEmailTaken,
		},
		{
			name: "Case-insensitive duplicate username",
			modify: func(request *auth.RegistrationRequest) {
				request.Username = "TESTCUSTOMER"
			},
			expected: auth.ErrUsernameTaken,
		},
		{
			name: "Case-insensitive duplicate email",
			modify: func(request *auth.RegistrationRequest) {
				request.Email = "CUSTOMER@EXAMPLE.COM"
			},
			expected: auth.ErrEmailTaken,
		},
	}

	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	prepareInstalledInstance(t, ctx, pool, true)

	appPool := createAppPool(t, ctx, pool)
	service := auth.NewRegistrationService(appPool)

	originalRequest := auth.RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	err := service.Register(ctx, originalRequest)

	if err != nil {
		t.Fatalf("Failed to register original customer: %v", err)
	}

	secondRequest := auth.RegistrationRequest{
		Username:    "anothercustomer",
		Email:       "another@example.com",
		DisplayName: "Another Customer",
		Password:    "AnotherPassword123",
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := secondRequest
			tc.modify(&request)

			err := service.Register(ctx, request)

			if !errors.Is(err, tc.expected) {
				t.Fatalf("Expected error %v, got %v", tc.expected, err)
			}

			var userCount int

			err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

			if err != nil {
				t.Fatalf("Failed to get user count: %v", err)
			}

			if userCount != 2 {
				t.Fatalf("Expected user count to be 2, got %d", userCount)
			}
		})
	}
}

func TestRegisterInvalidRequest(t *testing.T) {
	testCases := []struct {
		name   string
		modify func(*auth.RegistrationRequest)
	}{
		{
			name: "Invalid username",
			modify: func(request *auth.RegistrationRequest) {
				request.Username = "ab"
			},
		},
		{
			name: "Invalid email",
			modify: func(request *auth.RegistrationRequest) {
				request.Email = "owner@example"
			},
		},
		{
			name: "Invalid display name",
			modify: func(request *auth.RegistrationRequest) {
				request.DisplayName = ""
			},
		},
		{
			name: "Invalid password",
			modify: func(request *auth.RegistrationRequest) {
				request.Password = "weak"
			},
		},
	}

	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	prepareInstalledInstance(t, ctx, pool, true)

	appPool := createAppPool(t, ctx, pool)
	service := auth.NewRegistrationService(appPool)

	validRequest := auth.RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := validRequest
			tc.modify(&request)

			err := service.Register(ctx, request)

			if !errors.Is(err, auth.ErrInvalidRegistrationRequest) {
				t.Fatalf("Expected error ErrInvalidRegistrationRequest, got %v", err)
			}

			var userCount int

			err = appPool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

			if err != nil {
				t.Fatalf("Failed to get user count: %v", err)
			}

			if userCount != 1 {
				t.Fatalf("Expected user count to be 1, got %d", userCount)
			}
		})
	}
}

func TestRegisterSuccess(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	prepareInstalledInstance(t, ctx, pool, true)

	appPool := createAppPool(t, ctx, pool)
	service := auth.NewRegistrationService(appPool)

	queries := db.New(pool)

	request := auth.RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	err := service.Register(ctx, request)

	if err != nil {
		t.Fatalf("Failed to register customer: %v", err)
	}

	customer, err := queries.GetUserByUsername(ctx, request.Username)

	if err != nil {
		t.Fatalf("Failed to get user by username: %v", err)
	}

	if !customer.ID.Valid {
		t.Fatal("Expected customer ID to be valid")
	}

	if customer.Username != request.Username {
		t.Fatalf("Expected customer username to be '%v', got '%v'", request.Username, customer.Username)
	}

	if customer.Email != request.Email {
		t.Fatalf("Expected customer email to be '%v', got '%v'", request.Email, customer.Email)
	}

	if customer.DisplayName != request.DisplayName {
		t.Fatalf("Expected customer display name to be '%v', got '%v'", request.DisplayName, customer.DisplayName)
	}

	if customer.State != "active" {
		t.Fatalf("Expected customer state to be 'active', got '%v'", customer.State)
	}

	if customer.VerifiedAt.Valid {
		t.Fatal("Expected customer to be unverified")
	}

	role, err := queries.GetRoleByKey(ctx, "customer")

	if err != nil {
		t.Fatalf("Failed to get role by key: %v", err)
	}

	if role.ID != customer.RoleID {
		t.Fatalf("Expected customer to have 'Customer' role, got %v", customer.RoleID)
	}

	var passwordHash string

	err = pool.QueryRow(
		ctx,
		"SELECT password_hash FROM users WHERE id = $1",
		customer.ID,
	).Scan(&passwordHash)

	if err != nil {
		t.Fatalf("Failed to get customer password hash: %v", err)
	}

	if passwordHash == "" {
		t.Fatal("Expected a non-empty password hash")
	}

	if passwordHash == request.Password {
		t.Fatal("Expected password hash to differ from request password")
	}

	valid, err := auth.VerifyPassword(request.Password, passwordHash)

	if err != nil {
		t.Fatalf("Failed to verify customer password: %v", err)
	}

	if !valid {
		t.Fatal("Password is invalid")
	}

	var userCount int

	err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != 2 {
		t.Fatalf("Expected user count to be 2, got %d", userCount)
	}

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if !installation.OwnerID.Valid {
		t.Fatal("Expected installation owner ID to be valid")
	}

	if installation.OwnerID == customer.ID {
		t.Fatal("Expected installation owner ID to differ from new customer ID")
	}

	if !installation.RegistrationEnabled {
		t.Fatal("Expected registration to be enabled")
	}

	role, err = queries.GetRoleByKey(ctx, "super-administrator")

	if err != nil {
		t.Fatalf("Failed to get Super Administrator role by key: %v", err)
	}

	owner, err := queries.GetUserByID(ctx, installation.OwnerID)

	if err != nil {
		t.Fatalf("Failed to get owner by ID: %v", err)
	}

	if owner.RoleID != role.ID {
		t.Fatal("Expected owner to still have Super Administrator role")
	}
}

func TestRegisterRegistrationDisabled(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	prepareInstalledInstance(t, ctx, pool, false)

	appPool := createAppPool(t, ctx, pool)
	service := auth.NewRegistrationService(appPool)

	request := auth.RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	err := service.Register(ctx, request)

	if !errors.Is(err, auth.ErrRegistrationDisabled) {
		t.Fatalf("Expected ErrRegistrationDisabled, got %v", err)
	}

	var userCount int

	err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != 1 {
		t.Fatalf("Expected user count to be 1, got %d", userCount)
	}

	queries := db.New(pool)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if !installation.OwnerID.Valid {
		t.Fatal("Expected installation owner ID to be valid")
	}

	if !installation.CompletedAt.Valid {
		t.Fatal("Expected installation to be complete")
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected registration to be disabled")
	}
}

func TestRegisterInstallationIncomplete(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	appPool := createAppPool(t, ctx, pool)
	service := auth.NewRegistrationService(appPool)

	request := auth.RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	err := service.Register(ctx, request)

	if !errors.Is(err, auth.ErrInstallationIncomplete) {
		t.Fatalf("Expected ErrInstallationIncomplete, got %v", err)
	}

	var userCount int

	err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != 0 {
		t.Fatalf("Expected user count to be 0, got %d", userCount)
	}

	queries := db.New(pool)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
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

func createAppPool(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) *pgxpool.Pool {
	t.Helper()

	config := pool.Config()

	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE opendesk_app")
		return err
	}

	appPool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		t.Fatalf("Failed to create app pool: %v", err)
	}

	t.Cleanup(appPool.Close)

	err = appPool.Ping(ctx)

	if err != nil {
		t.Fatalf("Failed to ping app pool: %v", err)
	}

	var currentUser string

	err = appPool.QueryRow(ctx, "SELECT current_user").Scan(&currentUser)

	if err != nil {
		t.Fatalf("Failed to verify database user: %v", err)
	}

	if currentUser != "opendesk_app" {
		t.Fatalf("Expected database user to be 'opendesk_app', got '%v'", currentUser)
	}

	return appPool
}

func prepareInstalledInstance(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	registrationEnabled bool,
) {
	t.Helper()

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
		t.Fatalf("Failed to complete installation: %v", err)
	}

	queries := db.New(pool)

	_, err = queries.SetRegistrationEnabled(ctx, registrationEnabled)

	if err != nil {
		t.Fatalf("Failed to configure registration: %v", err)
	}
}
