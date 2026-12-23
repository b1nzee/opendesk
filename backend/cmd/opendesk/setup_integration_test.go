//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/httpapi"
	"github.com/b1nzee/opendesk/backend/internal/routes"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/b1nzee/opendesk/backend/internal/testutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSetupHTTPIntegrationConcurrency(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	setupPool := createSetupPool(t, ctx, pool)
	service := setup.NewService(setupPool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	payloadA := setup.InstallHTTPRequest{
		SetupToken:  issued.Token,
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	payloadB := payloadA
	payloadB.Username = "anotherowner"
	payloadB.Email = "anotherowner@example.com"
	payloadB.DisplayName = "Another Owner"
	payloadB.Password = "AnotherPassword123"

	router := newRouter(
		routes.Setup(service, "http://localhost:8080"),
	)

	type installationResult struct {
		payload  setup.InstallHTTPRequest
		recorder *httptest.ResponseRecorder
	}

	start := make(chan struct{})
	results := make(chan installationResult, 2)

	prepareRequest := func(payload setup.InstallHTTPRequest) *http.Request {
		body, err := json.Marshal(payload)

		if err != nil {
			t.Fatalf("Failed to marshal payload: %v", err)
		}

		request := httptest.NewRequestWithContext(
			ctx,
			http.MethodPost,
			"/api/v1/setup",
			bytes.NewReader(body),
		)

		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Origin", "http://localhost:8080")

		return request
	}

	requestA := prepareRequest(payloadA)
	requestB := prepareRequest(payloadB)

	recorderA := httptest.NewRecorder()
	recorderB := httptest.NewRecorder()

	install := func(
		payload setup.InstallHTTPRequest,
		request *http.Request,
		recorder *httptest.ResponseRecorder,
	) {
		<-start

		router.ServeHTTP(recorder, request)

		results <- installationResult{
			payload:  payload,
			recorder: recorder,
		}
	}

	go install(payloadA, requestA, recorderA)
	go install(payloadB, requestB, recorderB)

	close(start)

	firstResult := <-results
	secondResult := <-results

	var successCount, conflictCount int
	var successfulPayload setup.InstallHTTPRequest

	for _, result := range []installationResult{
		firstResult,
		secondResult,
	} {
		switch result.recorder.Code {
		case http.StatusCreated:
			successCount++
			successfulPayload = result.payload

			var data setup.InstallHTTPResponse

			err := json.NewDecoder(result.recorder.Body).Decode(&data)

			if err != nil {
				t.Fatalf("Failed to decode successful response: %v", err)
			}

			if !data.Installed {
				t.Fatal("Expected installation to be successful")
			}

			if result.recorder.Header().Get("Content-Type") != "application/json" {
				t.Fatal("Expected response Content-Type to be application/json")
			}

			if result.recorder.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("Expected response Cache-Control to be no-store")
			}

		case http.StatusConflict:
			conflictCount++

			assertSetupHTTPError(
				t,
				result.recorder,
				http.StatusConflict,
				"already_installed",
			)

		default:
			t.Fatalf(
				"Expected HTTP status 201 or 409, got %d",
				result.recorder.Code,
			)
		}
	}

	if successCount != 1 {
		t.Fatalf("Expected exactly 1 successful installation, got %d", successCount)
	}

	if conflictCount != 1 {
		t.Fatalf("Expected exactly 1 installation conflict, got %d", conflictCount)
	}

	queries := db.New(pool)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get installation state: %v", err)
	}

	if installation.ID != 1 {
		t.Fatalf("Expected installation state ID to be 1, got %d", installation.ID)
	}

	if !installation.OwnerID.Valid {
		t.Fatal("Expected installation owner ID to be valid")
	}

	if !installation.CompletedAt.Valid {
		t.Fatal("Expected installation completion timestamp to be valid")
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected installation registration to be disabled")
	}

	owner, err := queries.GetUserByID(ctx, installation.OwnerID)

	if err != nil {
		t.Fatalf("Failed to get installation owner: %v", err)
	}

	if owner.ID != installation.OwnerID {
		t.Fatal("Expected owner ID to match installation owner ID")
	}

	if owner.Username != successfulPayload.Username {
		t.Fatalf(
			"Expected owner username to be '%v', got '%v'",
			successfulPayload.Username,
			owner.Username,
		)
	}

	if owner.Email != successfulPayload.Email {
		t.Fatalf(
			"Expected owner email to be '%v', got '%v'",
			successfulPayload.Email,
			owner.Email,
		)
	}

	if owner.DisplayName != successfulPayload.DisplayName {
		t.Fatalf(
			"Expected owner display name to be '%v', got '%v'",
			successfulPayload.DisplayName,
			owner.DisplayName,
		)
	}

	if owner.State != "active" {
		t.Fatalf("Expected owner state to be active, got %v", owner.State)
	}

	role, err := queries.GetRoleByKey(ctx, "super-administrator")

	if err != nil {
		t.Fatalf("Failed to get Super Administrator role: %v", err)
	}

	if owner.RoleID != role.ID {
		t.Fatal("Expected owner to have Super Administrator role")
	}

	var passwordHash string

	err = pool.QueryRow(
		ctx,
		"SELECT password_hash FROM users WHERE id = $1",
		owner.ID,
	).Scan(&passwordHash)

	if err != nil {
		t.Fatalf("Failed to get owner password hash: %v", err)
	}

	if passwordHash == "" {
		t.Fatal("Expected a non-empty password hash")
	}

	if passwordHash == successfulPayload.Password {
		t.Fatal("Expected password hash to differ from plaintext password")
	}

	passwordValid, err := auth.VerifyPassword(
		successfulPayload.Password,
		passwordHash,
	)

	if err != nil {
		t.Fatalf("Failed to verify owner password: %v", err)
	}

	if !passwordValid {
		t.Fatal("Expected successful payload password to be valid")
	}

	var userCount int

	err = pool.QueryRow(
		ctx,
		"SELECT COUNT(*) FROM users",
	).Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != 1 {
		t.Fatalf("Expected exactly 1 user, got %d", userCount)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if credentials.SetupHash != nil {
		t.Fatal("Expected setup hash to be cleared")
	}

	if credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiration timestamp to be cleared")
	}
}

func TestSetupHTTPIntegrationAlreadyInstalled(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	setupPool := createSetupPool(t, ctx, pool)

	service := setup.NewService(setupPool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	payload := setup.InstallHTTPRequest{
		SetupToken:  issued.Token,
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	router := newRouter(
		routes.Setup(service, "http://localhost:8080"),
	)

	recorder := sendSetupRequest(t, router, payload)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("Expected HTTP status 201, got %d", recorder.Code)
	}

	queries := db.New(pool)

	initialState, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get initial installation state: %v", err)
	}

	secondPayload := payload
	secondPayload.Username = "anotherowner"
	secondPayload.Email = "anotherowner@example.com"
	secondPayload.DisplayName = "Another Owner"

	recorder = sendSetupRequest(t, router, secondPayload)

	assertSetupHTTPError(t, recorder, http.StatusConflict, "already_installed")

	newState, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get new installation state: %v", err)
	}

	if !initialState.OwnerID.Valid || !newState.OwnerID.Valid {
		t.Fatal("Expected initial and new state owner IDs to be valid")
	}

	if initialState.OwnerID != newState.OwnerID {
		t.Fatalf("Expected initial state owner ID to match new state, got %v", newState.OwnerID)
	}

	if !initialState.CompletedAt.Valid || !newState.CompletedAt.Valid {
		t.Fatal("Expected initial and new state completion timestamps to be valid")
	}

	if !initialState.CompletedAt.Time.Equal(newState.CompletedAt.Time) {
		t.Fatalf("Expected initial state completion timestamp to match new state, got %v", newState.CompletedAt.Time)
	}

	if newState.RegistrationEnabled {
		t.Fatal("Expected installation registration to be disabled")
	}

	var userCount int

	err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != 1 {
		t.Fatalf("Expected user count to be 1, got %d", userCount)
	}

	owner, err := queries.GetUserByID(ctx, newState.OwnerID)

	if err != nil {
		t.Fatalf("Failed to get user by ID: %v", err)
	}

	if owner.ID != newState.OwnerID {
		t.Fatalf("Expected owner ID to match installation state owner ID, got %v", owner.ID)
	}

	if owner.Username != payload.Username {
		t.Fatalf("Expected owner username to match '%v', got '%v'", payload.Username, owner.Username)
	}

	if owner.Email != payload.Email {
		t.Fatalf("Expected owner email to match '%v', got '%v'", payload.Email, owner.Email)
	}

	if owner.DisplayName != payload.DisplayName {
		t.Fatalf("Expected owner display name to match '%v', got '%v'", payload.DisplayName, owner.DisplayName)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if credentials.SetupHash != nil {
		t.Fatal("Expected setup hash to be empty")
	}

	if credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiry to be invalid")
	}
}

func TestSetupHTTPIntegrationInvalidRequest(t *testing.T) {
	testCases := []struct {
		name   string
		modify func(*setup.InstallHTTPRequest)
	}{
		{
			name: "Invalid username",
			modify: func(request *setup.InstallHTTPRequest) {
				request.Username = "ab"
			},
		},
		{
			name: "Invalid email",
			modify: func(request *setup.InstallHTTPRequest) {
				request.Email = "owner@example"
			},
		},
		{
			name: "Invalid display name",
			modify: func(request *setup.InstallHTTPRequest) {
				request.DisplayName = ""
			},
		},
		{
			name: "Invalid password",
			modify: func(request *setup.InstallHTTPRequest) {
				request.Password = "weak"
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
			ctx := context.Background()

			setupPool := createSetupPool(t, ctx, pool)

			service := setup.NewService(setupPool)

			issued, err := service.IssueSetupToken(ctx)

			if err != nil {
				t.Fatalf("Failed to issue setup token: %v", err)
			}

			payload := setup.InstallHTTPRequest{
				SetupToken:  issued.Token,
				Username:    "testowner",
				Email:       "owner@example.com",
				DisplayName: "Test Owner",
				Password:    "SecurePassword123",
			}

			tc.modify(&payload)

			router := newRouter(
				routes.Setup(service, "http://localhost:8080"),
			)

			recorder := sendSetupRequest(t, router, payload)

			tokenHash := setup.HashSetupToken(issued.Token)

			assertSetupHTTPError(t, recorder, http.StatusUnprocessableEntity, "validation_failed")
			assertSetupHTTPUnchanged(t, ctx, pool, tokenHash, issued.ExpiresAt)
		})
	}
}

func TestSetupHTTPIntegrationExpiredToken(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	setupPool := createSetupPool(t, ctx, pool)

	service := setup.NewService(setupPool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	payload := setup.InstallHTTPRequest{
		SetupToken:  issued.Token,
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	expiry := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)

	queries := db.New(setupPool)

	tokenHash := setup.HashSetupToken(issued.Token)

	_, err = queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: tokenHash[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiry,
			Valid: true,
		},
	})

	if err != nil {
		t.Fatalf("Failed to store setup token: %v", err)
	}

	router := newRouter(
		routes.Setup(service, "http://localhost:8080"),
	)

	recorder := sendSetupRequest(t, router, payload)

	assertSetupHTTPError(t, recorder, http.StatusForbidden, "invalid_setup_token")
	assertSetupHTTPUnchanged(t, ctx, pool, tokenHash, expiry)
}

func TestSetupHTTPIntegrationInvalidToken(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	setupPool := createSetupPool(t, ctx, pool)

	service := setup.NewService(setupPool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	payload := setup.InstallHTTPRequest{
		SetupToken:  issued.Token + "a",
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	router := newRouter(
		routes.Setup(service, "http://localhost:8080"),
	)

	recorder := sendSetupRequest(t, router, payload)

	tokenHash := setup.HashSetupToken(issued.Token)

	assertSetupHTTPError(t, recorder, http.StatusForbidden, "invalid_setup_token")
	assertSetupHTTPUnchanged(t, ctx, pool, tokenHash, issued.ExpiresAt)
}

func TestSetupHTTPIntegrationSuccess(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)
	ctx := context.Background()

	setupPool := createSetupPool(t, ctx, pool)

	service := setup.NewService(setupPool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	payload := setup.InstallHTTPRequest{
		SetupToken:  issued.Token,
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	router := newRouter(
		routes.Setup(service, "http://localhost:8080"),
	)

	recorder := sendSetupRequest(t, router, payload)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("Expected HTTP status 201, got %d", response.StatusCode)
	}

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
	}

	var data setup.InstallHTTPResponse

	err = json.NewDecoder(response.Body).Decode(&data)

	if err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	if !data.Installed {
		t.Fatal("Expected installation to be successful")
	}

	queries := db.New(pool)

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
		t.Fatalf("Failed to get user by ID: %v", err)
	}

	if installation.OwnerID != owner.ID {
		t.Fatalf("Expected owner ID to match installation owner ID. Got: %v, expected: %v", owner.ID, installation.OwnerID)
	}

	if owner.Username != payload.Username {
		t.Fatalf("Expected owner username to be '%v', got '%v'", payload.Username, owner.Username)
	}

	if owner.Email != payload.Email {
		t.Fatalf("Expected owner email to be '%v', got '%v'", payload.Email, owner.Email)
	}

	if owner.DisplayName != payload.DisplayName {
		t.Fatalf("Expected owner display name to be '%v', got '%v'", payload.DisplayName, owner.DisplayName)
	}

	if owner.State != "active" {
		t.Fatalf("Expected owner state to be 'active', got '%v'", owner.State)
	}

	superAdministratorRole, err := queries.GetRoleByKey(ctx, "super-administrator")

	if err != nil {
		t.Fatalf("Failed to get Super Administrator role: %v", err)
	}

	if superAdministratorRole.ID != owner.RoleID {
		t.Fatalf("Expected owner to have Super Administrator role, got: %v", owner.RoleID)
	}

	var passwordHash string

	err = pool.QueryRow(
		ctx,
		"SELECT password_hash FROM users WHERE id = $1",
		owner.ID,
	).Scan(&passwordHash)

	if err != nil {
		t.Fatalf("Failed to get owner password hash: %v", err)
	}

	if passwordHash == "" {
		t.Fatal("Expected a non-empty password hash")
	}

	if passwordHash == payload.Password {
		t.Fatal("Expected password hash to not match the original plaintext password")
	}

	passwordValid, err := auth.VerifyPassword(payload.Password, passwordHash)

	if err != nil {
		t.Fatalf("Failed to verify password: %v", err)
	}

	if !passwordValid {
		t.Fatal("Password is invalid")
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

	var userCount int

	err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != 1 {
		t.Fatalf("Expected user count to be 1, got %d", userCount)
	}
}

func createSetupPool(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) *pgxpool.Pool {
	t.Helper()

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
		t.Fatalf("Failed to verify database user: %v", err)
	}

	if currentUser != "opendesk_setup" {
		t.Fatalf("Expected database user to be 'opendesk_setup', got '%v'", currentUser)
	}

	return setupPool
}

func sendSetupRequest(
	t *testing.T,
	router http.Handler,
	payload setup.InstallHTTPRequest,
) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)

	if err != nil {
		t.Fatalf("Failed to convert payload to JSON: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/setup", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:8080")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func assertSetupHTTPError(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
	expectedStatus int,
	expectedCode string,
) {
	t.Helper()

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != expectedStatus {
		t.Fatalf("Expected HTTP status %d, got %d", expectedStatus, response.StatusCode)
	}

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
	}

	var data httpapi.ErrorResponse

	err := json.NewDecoder(response.Body).Decode(&data)

	if err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	if data.Code != expectedCode {
		t.Fatalf("Expected response code to be '%v', got '%v'", expectedCode, data.Code)
	}

	if data.Message == "" {
		t.Fatal("Expected a non-empty error message")
	}
}

func assertSetupHTTPUnchanged(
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
		t.Fatalf("Expected installation owner ID to be invalid, got %v", installation.OwnerID)
	}

	if installation.CompletedAt.Valid {
		t.Fatalf("Expected installation completion timestamp to be invalid, got %v", installation.CompletedAt.Time)
	}

	if installation.RegistrationEnabled {
		t.Fatal("Expected installation registration to be disabled")
	}

	var userCount int

	err = pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != 0 {
		t.Fatalf("Expected user count to be 0, got %d", userCount)
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		t.Fatalf("Failed to get setup credentials: %v", err)
	}

	if !credentials.SetupExpiresAt.Valid {
		t.Fatal("Expected setup expiry to be valid")
	}

	if !credentials.SetupExpiresAt.Time.Equal(expectedExpiry) {
		t.Fatalf("Expected stored setup expiry to match issued expiry, got %v", credentials.SetupExpiresAt.Time)
	}

	if !bytes.Equal(expectedHash[:], credentials.SetupHash) {
		t.Fatal("Expected issued setup hash to match stored setup hash")
	}
}
