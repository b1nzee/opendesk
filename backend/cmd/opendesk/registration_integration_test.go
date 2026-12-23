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
	"github.com/b1nzee/opendesk/backend/internal/routes"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/b1nzee/opendesk/backend/internal/testutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRegistrationHTTPIntegrationSuccess(t *testing.T) {
	fixture := prepareRegistrationHTTPFixture(t, true, true)

	payload := validRegistrationHTTPPayload()

	recorder := sendRegistrationHTTPRequest(
		fixture,
		marshalRegistrationHTTPPayload(t, payload),
	)

	assertRegistrationHTTPSuccess(t, recorder)
	assertRegistrationHTTPStoredCustomer(t, fixture, payload)
	assertRegistrationHTTPUserCount(t, fixture, 2)

	fixture.assertStateUnchanged()
}

func TestRegistrationHTTPIntegrationInstallationIncomplete(t *testing.T) {
	fixture := prepareRegistrationHTTPFixture(t, false, false)

	recorder := sendRegistrationHTTPRequest(
		fixture,
		marshalRegistrationHTTPPayload(t, validRegistrationHTTPPayload()),
	)

	testutil.AssertErrorResponse(
		t,
		recorder,
		http.StatusConflict,
		"installation_incomplete",
	)

	assertRegistrationHTTPUserCount(t, fixture, 0)

	fixture.assertStateUnchanged()
}

func TestRegistrationHTTPIntegrationRegistrationDisabled(t *testing.T) {
	fixture := prepareRegistrationHTTPFixture(t, true, false)

	recorder := sendRegistrationHTTPRequest(
		fixture,
		marshalRegistrationHTTPPayload(t, validRegistrationHTTPPayload()),
	)

	testutil.AssertErrorResponse(
		t,
		recorder,
		http.StatusForbidden,
		"registration_disabled",
	)

	assertRegistrationHTTPUserCount(t, fixture, 1)

	fixture.assertStateUnchanged()
}

func TestRegistrationHTTPIntegrationInvalidRequest(t *testing.T) {
	testCases := []struct {
		name   string
		modify func(*auth.RegistrationHTTPRequest)
	}{
		{
			name: "Invalid username",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Username = "ab"
			},
		},
		{
			name: "Invalid email",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Email = "customer@example"
			},
		},
		{
			name: "Invalid display name",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.DisplayName = ""
			},
		},
		{
			name: "Invalid password",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Password = "weak"
			},
		},
		{
			name: "Username containing spaces",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Username = "Test Customer"
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepareRegistrationHTTPFixture(t, true, true)

			payload := validRegistrationHTTPPayload()
			tc.modify(&payload)

			recorder := sendRegistrationHTTPRequest(
				fixture,
				marshalRegistrationHTTPPayload(t, payload),
			)

			testutil.AssertErrorResponse(
				t,
				recorder,
				http.StatusUnprocessableEntity,
				"validation_failed",
			)

			assertRegistrationHTTPUserCount(t, fixture, 1)

			fixture.assertStateUnchanged()
		})
	}
}

func TestRegistrationHTTPIntegrationDuplicateAccount(t *testing.T) {
	testCases := []struct {
		name   string
		modify func(*auth.RegistrationHTTPRequest)
	}{
		{
			name: "Duplicate username",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Username = "testcustomer"
			},
		},
		{
			name: "Duplicate email",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Email = "customer@example.com"
			},
		},
		{
			name: "Case-insensitive duplicate username",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Username = "TESTCUSTOMER"
			},
		},
		{
			name: "Case-insensitive duplicate email",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Email = "CUSTOMER@EXAMPLE.COM"
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepareRegistrationHTTPFixture(t, true, true)

			originalPayload := validRegistrationHTTPPayload()

			recorder := sendRegistrationHTTPRequest(
				fixture,
				marshalRegistrationHTTPPayload(t, originalPayload),
			)

			assertRegistrationHTTPSuccess(t, recorder)

			secondPayload := auth.RegistrationHTTPRequest{
				Username:    "anothercustomer",
				Email:       "another@example.com",
				DisplayName: "Another Customer",
				Password:    "AnotherPassword123",
			}

			tc.modify(&secondPayload)

			recorder = sendRegistrationHTTPRequest(
				fixture,
				marshalRegistrationHTTPPayload(t, secondPayload),
			)

			testutil.AssertErrorResponse(
				t,
				recorder,
				http.StatusConflict,
				"account_conflict",
			)

			assertRegistrationHTTPUserCount(t, fixture, 2)

			assertRegistrationHTTPStoredCustomer(
				t,
				fixture,
				originalPayload,
			)

			fixture.assertStateUnchanged()
		})
	}
}

func TestRegistrationHTTPIntegrationRejectsPrivilegedFields(t *testing.T) {
	testCases := []struct {
		name  string
		field string
		value any
	}{
		{
			name:  "Super Administrator role ID",
			field: "role_id",
			value: "11111111-1111-4111-8111-111111111111",
		},
		{
			name:  "Role key",
			field: "role",
			value: "super-administrator",
		},
		{
			name:  "Permissions",
			field: "permissions",
			value: []string{"users.manage"},
		},
		{
			name:  "Verified timestamp",
			field: "verified_at",
			value: "2026-12-22T00:00:00Z",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepareRegistrationHTTPFixture(t, true, true)

			payload := validRegistrationHTTPPayload()

			body := map[string]any{
				"username":     payload.Username,
				"email":        payload.Email,
				"display_name": payload.DisplayName,
				"password":     payload.Password,
				tc.field:       tc.value,
			}

			recorder := sendRegistrationHTTPRequest(
				fixture,
				marshalRegistrationHTTPPayload(t, body),
			)

			testutil.AssertErrorResponse(
				t,
				recorder,
				http.StatusBadRequest,
				"invalid_request",
			)

			assertRegistrationHTTPUserCount(t, fixture, 1)

			fixture.assertStateUnchanged()
		})
	}
}

func TestRegistrationHTTPIntegrationRegistrationSettingChanges(t *testing.T) {
	fixture := prepareRegistrationHTTPFixture(t, true, false)

	payload := validRegistrationHTTPPayload()
	body := marshalRegistrationHTTPPayload(t, payload)

	recorder := sendRegistrationHTTPRequest(fixture, body)

	testutil.AssertErrorResponse(
		t,
		recorder,
		http.StatusForbidden,
		"registration_disabled",
	)

	assertRegistrationHTTPUserCount(t, fixture, 1)

	queries := db.New(fixture.pool)

	_, err := queries.SetRegistrationEnabled(fixture.ctx, true)

	if err != nil {
		t.Fatalf("Failed to enable registration: %v", err)
	}

	recorder = sendRegistrationHTTPRequest(fixture, body)

	assertRegistrationHTTPSuccess(t, recorder)
	assertRegistrationHTTPStoredCustomer(t, fixture, payload)
	assertRegistrationHTTPUserCount(t, fixture, 2)

	_, err = queries.SetRegistrationEnabled(fixture.ctx, false)

	if err != nil {
		t.Fatalf("Failed to disable registration: %v", err)
	}

	secondPayload := auth.RegistrationHTTPRequest{
		Username:    "anothercustomer",
		Email:       "another@example.com",
		DisplayName: "Another Customer",
		Password:    "AnotherPassword123",
	}

	recorder = sendRegistrationHTTPRequest(
		fixture,
		marshalRegistrationHTTPPayload(t, secondPayload),
	)

	testutil.AssertErrorResponse(
		t,
		recorder,
		http.StatusForbidden,
		"registration_disabled",
	)

	assertRegistrationHTTPUserCount(t, fixture, 2)

	fixture.assertStateUnchanged()
}

func TestRegistrationHTTPIntegrationConcurrency(t *testing.T) {
	testCases := []struct {
		name   string
		modify func(*auth.RegistrationHTTPRequest)
	}{
		{
			name: "Concurrent duplicate username",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Username = "testcustomer"
			},
		},
		{
			name: "Concurrent duplicate email",
			modify: func(request *auth.RegistrationHTTPRequest) {
				request.Email = "customer@example.com"
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepareRegistrationHTTPFixture(t, true, true)

			payloadA := validRegistrationHTTPPayload()

			payloadB := auth.RegistrationHTTPRequest{
				Username:    "anothercustomer",
				Email:       "another@example.com",
				DisplayName: "Another Customer",
				Password:    "AnotherPassword123",
			}

			tc.modify(&payloadB)

			bodyA := marshalRegistrationHTTPPayload(t, payloadA)
			bodyB := marshalRegistrationHTTPPayload(t, payloadB)

			type registrationResult struct {
				payload  auth.RegistrationHTTPRequest
				recorder *httptest.ResponseRecorder
			}

			start := make(chan struct{})
			results := make(chan registrationResult, 2)

			register := func(
				payload auth.RegistrationHTTPRequest,
				body []byte,
			) {
				<-start

				results <- registrationResult{
					payload:  payload,
					recorder: sendRegistrationHTTPRequest(fixture, body),
				}
			}

			go register(payloadA, bodyA)
			go register(payloadB, bodyB)

			close(start)

			firstResult := <-results
			secondResult := <-results

			var successCount, conflictCount int
			var successfulPayload auth.RegistrationHTTPRequest

			for _, result := range []registrationResult{
				firstResult,
				secondResult,
			} {
				switch result.recorder.Code {
				case http.StatusCreated:
					successCount++
					successfulPayload = result.payload

					assertRegistrationHTTPSuccess(t, result.recorder)

				case http.StatusConflict:
					conflictCount++

					testutil.AssertErrorResponse(
						t,
						result.recorder,
						http.StatusConflict,
						"account_conflict",
					)

				default:
					t.Fatalf(
						"Unexpected HTTP status %d",
						result.recorder.Code,
					)
				}
			}

			if successCount != 1 {
				t.Fatalf("Expected 1 successful request, got %d", successCount)
			}

			if conflictCount != 1 {
				t.Fatalf("Expected 1 conflicted request, got %d", conflictCount)
			}

			assertRegistrationHTTPUserCount(t, fixture, 2)

			assertRegistrationHTTPStoredCustomer(
				t,
				fixture,
				successfulPayload,
			)

			fixture.assertStateUnchanged()
		})
	}
}

type registrationHTTPFixture struct {
	ctx                  context.Context
	pool                 *pgxpool.Pool
	router               http.Handler
	assertStateUnchanged func()
}

func prepareRegistrationHTTPFixture(
	t *testing.T,
	installed bool,
	registrationEnabled bool,
) registrationHTTPFixture {
	t.Helper()

	pool := testutil.SetupIsolatedTestDatabase(t, database.Connect)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	t.Cleanup(cancel)

	queries := db.New(pool)

	if installed {
		service := setup.NewService(pool)

		issued, err := service.IssueSetupToken(ctx)

		if err != nil {
			t.Fatalf("Failed to issue setup token: %v", err)
		}

		err = service.Install(ctx, setup.InstallationRequest{
			SetupToken:  issued.Token,
			Username:    "testowner",
			Email:       "owner@example.com",
			DisplayName: "Test Owner",
			Password:    "SecurePassword123",
		})

		if err != nil {
			t.Fatalf("Failed to complete installation: %v", err)
		}
	}

	_, err := queries.SetRegistrationEnabled(ctx, registrationEnabled)

	if err != nil {
		t.Fatalf("Failed to configure registration: %v", err)
	}

	initialState, err := queries.GetInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to get initial installation state: %v", err)
	}

	appPool := createRegistrationHTTPAppPool(t, ctx, pool)

	registrar := auth.NewRegistrationService(appPool)

	router := newRouter(
		routes.Registration(registrar, testutil.AppOrigin),
	)

	assertStateUnchanged := func() {
		t.Helper()

		currentState, err := queries.GetInstallationState(ctx)

		if err != nil {
			t.Fatalf("Failed to get current installation state: %v", err)
		}

		if currentState.ID != initialState.ID {
			t.Fatal("Expected installation state ID to remain unchanged")
		}

		if currentState.OwnerID != initialState.OwnerID {
			t.Fatal("Expected installation owner ID to remain unchanged")
		}

		if currentState.CompletedAt.Valid != initialState.CompletedAt.Valid {
			t.Fatal("Expected installation completion validity to remain unchanged")
		}

		if initialState.CompletedAt.Valid &&
			!currentState.CompletedAt.Time.Equal(initialState.CompletedAt.Time) {
			t.Fatal("Expected installation completion timestamp to remain unchanged")
		}

		if currentState.RegistrationEnabled != initialState.RegistrationEnabled {
			t.Fatal("Expected registration setting to remain unchanged")
		}

		if installed {
			owner, err := queries.GetUserByID(ctx, currentState.OwnerID)

			if err != nil {
				t.Fatalf("Failed to get installation owner: %v", err)
			}

			role, err := queries.GetRoleByKey(ctx, "super-administrator")

			if err != nil {
				t.Fatalf("Failed to get Super Administrator role: %v", err)
			}

			if owner.RoleID != role.ID {
				t.Fatal("Expected installation owner to retain Super Administrator role")
			}

			if owner.Username != "testowner" ||
				owner.Email != "owner@example.com" ||
				owner.DisplayName != "Test Owner" {
				t.Fatal("Expected installation owner details to remain unchanged")
			}
		}
	}

	return registrationHTTPFixture{
		ctx:                  ctx,
		pool:                 pool,
		router:               router,
		assertStateUnchanged: assertStateUnchanged,
	}
}

func createRegistrationHTTPAppPool(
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
		t.Fatalf("Failed to create application pool: %v", err)
	}

	t.Cleanup(appPool.Close)

	err = appPool.Ping(ctx)

	if err != nil {
		t.Fatalf("Failed to ping application pool: %v", err)
	}

	var currentUser string

	err = appPool.QueryRow(
		ctx,
		"SELECT current_user",
	).Scan(&currentUser)

	if err != nil {
		t.Fatalf("Failed to verify application database role: %v", err)
	}

	if currentUser != "opendesk_app" {
		t.Fatalf(
			"Expected database role 'opendesk_app', got '%v'",
			currentUser,
		)
	}

	return appPool
}

func validRegistrationHTTPPayload() auth.RegistrationHTTPRequest {
	return auth.RegistrationHTTPRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}
}

func marshalRegistrationHTTPPayload(
	t *testing.T,
	payload any,
) []byte {
	t.Helper()

	body, err := json.Marshal(payload)

	if err != nil {
		t.Fatalf("Failed to marshal registration payload: %v", err)
	}

	return body
}

func sendRegistrationHTTPRequest(
	fixture registrationHTTPFixture,
	body []byte,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/register",
		bytes.NewReader(body),
	).WithContext(fixture.ctx)

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", testutil.AppOrigin)

	recorder := httptest.NewRecorder()
	fixture.router.ServeHTTP(recorder, request)

	return recorder
}

func assertRegistrationHTTPSuccess(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) {
	t.Helper()

	if recorder.Code != http.StatusCreated {
		t.Fatalf("Expected HTTP status 201, got %d", recorder.Code)
	}

	testutil.AssertResponseHeaders(t, recorder)

	if len(recorder.Header().Values("Set-Cookie")) != 0 {
		t.Fatal("Expected registration not to issue session cookies")
	}

	var response auth.RegistrationHTTPResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)

	if err != nil {
		t.Fatalf("Failed to decode registration response: %v", err)
	}

	if !response.Registered {
		t.Fatal("Expected registration to be successful")
	}
}

func assertRegistrationHTTPUserCount(
	t *testing.T,
	fixture registrationHTTPFixture,
	expectedCount int,
) {
	t.Helper()

	var userCount int

	err := fixture.pool.QueryRow(
		fixture.ctx,
		"SELECT COUNT(*) FROM users",
	).Scan(&userCount)

	if err != nil {
		t.Fatalf("Failed to get user count: %v", err)
	}

	if userCount != expectedCount {
		t.Fatalf(
			"Expected user count to be %d, got %d",
			expectedCount,
			userCount,
		)
	}
}

func assertRegistrationHTTPStoredCustomer(
	t *testing.T,
	fixture registrationHTTPFixture,
	expected auth.RegistrationHTTPRequest,
) {
	t.Helper()

	queries := db.New(fixture.pool)

	customer, err := queries.GetUserByUsername(
		fixture.ctx,
		expected.Username,
	)

	if err != nil {
		t.Fatalf("Failed to get registered customer: %v", err)
	}

	if !customer.ID.Valid {
		t.Fatal("Expected customer ID to be valid")
	}

	if customer.Username != expected.Username {
		t.Fatalf(
			"Expected username '%v', got '%v'",
			expected.Username,
			customer.Username,
		)
	}

	if customer.Email != expected.Email {
		t.Fatalf(
			"Expected email '%v', got '%v'",
			expected.Email,
			customer.Email,
		)
	}

	if customer.DisplayName != expected.DisplayName {
		t.Fatalf(
			"Expected display name '%v', got '%v'",
			expected.DisplayName,
			customer.DisplayName,
		)
	}

	if customer.State != "active" {
		t.Fatalf("Expected customer state 'active', got '%v'", customer.State)
	}

	if customer.VerifiedAt.Valid {
		t.Fatal("Expected registered customer to be unverified")
	}

	role, err := queries.GetRoleByKey(fixture.ctx, "customer")

	if err != nil {
		t.Fatalf("Failed to get Customer role: %v", err)
	}

	if customer.RoleID != role.ID {
		t.Fatalf("Expected customer to have Customer role, got %v", customer.RoleID)
	}

	var passwordHash string

	err = fixture.pool.QueryRow(
		fixture.ctx,
		"SELECT password_hash FROM users WHERE id = $1",
		customer.ID,
	).Scan(&passwordHash)

	if err != nil {
		t.Fatalf("Failed to get customer password hash: %v", err)
	}

	if passwordHash == "" {
		t.Fatal("Expected a non-empty password hash")
	}

	if passwordHash == expected.Password {
		t.Fatal("Expected password hash to differ from plaintext password")
	}

	valid, err := auth.VerifyPassword(expected.Password, passwordHash)

	if err != nil {
		t.Fatalf("Failed to verify customer password: %v", err)
	}

	if !valid {
		t.Fatal("Expected customer password to be valid")
	}
}
