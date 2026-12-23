package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/httpapi"
	"github.com/b1nzee/opendesk/backend/internal/testutil"
)

const registrationRouteBody = `{
	"username": "testcustomer",
	"email": "customer@example.com",
	"display_name": "Test Customer",
	"password": "SecurePassword123"
}`

type fakeRegistrar struct {
	err      error
	calls    int
	received auth.RegistrationRequest
}

func (f *fakeRegistrar) Register(
	ctx context.Context,
	request auth.RegistrationRequest,
) error {
	f.calls++
	f.received = request

	return f.err
}

func TestRegistrationRouteSuccess(t *testing.T) {
	registrar := &fakeRegistrar{}
	router := testRouter(
		Registration(registrar, testutil.AppOrigin),
	)

	recorder := sendRegistrationRouteRequest(
		router,
		http.MethodPost,
		testutil.AppOrigin,
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("Expected HTTP status 201, got %d", recorder.Code)
	}

	if registrar.calls != 1 {
		t.Fatalf("Expected registrar calls to be 1, got %d", registrar.calls)
	}

	expectedRequest := auth.RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	if registrar.received != expectedRequest {
		t.Fatal("Expected received registration request to match submitted request")
	}

	assertRegistrationRouteHeaders(t, recorder)

	var response auth.RegistrationHTTPResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)

	if err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	if !response.Registered {
		t.Fatal("Expected registration to be successful")
	}
}

func TestRegistrationRouteInvalidOrigin(t *testing.T) {
	testCases := []struct {
		name   string
		origin string
	}{
		{
			name:   "Incorrect origin",
			origin: "https://example.com",
		},
		{
			name:   "Missing origin",
			origin: "",
		},
		{
			name:   "Null origin",
			origin: "null",
		},
		{
			name:   "Incorrect scheme",
			origin: "https://localhost:8080",
		},
		{
			name:   "Incorrect port",
			origin: "http://localhost:3000",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			registrar := &fakeRegistrar{}
			router := testRouter(
				Registration(registrar, testutil.AppOrigin),
			)

			recorder := sendRegistrationRouteRequest(
				router,
				http.MethodPost,
				tc.origin,
			)

			assertRegistrationRouteError(
				t,
				recorder,
				http.StatusForbidden,
				"invalid_origin",
			)

			if registrar.calls != 0 {
				t.Fatalf(
					"Expected registrar calls to be 0, got %d",
					registrar.calls,
				)
			}
		})
	}
}

func TestRegistrationRouteMissingAllowedOrigin(t *testing.T) {
	registrar := &fakeRegistrar{}
	router := testRouter(Registration(registrar, ""))

	recorder := sendRegistrationRouteRequest(
		router,
		http.MethodPost,
		testutil.AppOrigin,
	)

	assertRegistrationRouteError(
		t,
		recorder,
		http.StatusForbidden,
		"invalid_origin",
	)

	if registrar.calls != 0 {
		t.Fatalf("Expected registrar calls to be 0, got %d", registrar.calls)
	}
}

func TestRegistrationRouteRateLimited(t *testing.T) {
	registrar := &fakeRegistrar{}
	router := testRouter(
		Registration(registrar, testutil.AppOrigin),
	)

	expectedStatuses := []int{
		http.StatusCreated,
		http.StatusCreated,
		http.StatusCreated,
		http.StatusCreated,
		http.StatusCreated,
		http.StatusTooManyRequests,
		http.StatusTooManyRequests,
	}

	for _, expectedStatus := range expectedStatuses {
		recorder := sendRegistrationRouteRequest(
			router,
			http.MethodPost,
			testutil.AppOrigin,
		)

		if recorder.Code != expectedStatus {
			t.Fatalf(
				"Expected HTTP status %d, got %d",
				expectedStatus,
				recorder.Code,
			)
		}

		if expectedStatus == http.StatusTooManyRequests {
			assertRegistrationRouteError(
				t,
				recorder,
				http.StatusTooManyRequests,
				"rate_limit_exceeded",
			)
		}
	}

	if registrar.calls != 5 {
		t.Fatalf("Expected registrar calls to be 5, got %d", registrar.calls)
	}
}

func TestRegistrationRouteInvalidOriginDoesNotConsumeRateLimit(t *testing.T) {
	registrar := &fakeRegistrar{}
	router := testRouter(
		Registration(registrar, testutil.AppOrigin),
	)

	for range 10 {
		recorder := sendRegistrationRouteRequest(
			router,
			http.MethodPost,
			"https://example.com",
		)

		assertRegistrationRouteError(
			t,
			recorder,
			http.StatusForbidden,
			"invalid_origin",
		)
	}

	if registrar.calls != 0 {
		t.Fatalf("Expected registrar calls to be 0, got %d", registrar.calls)
	}

	for range 5 {
		recorder := sendRegistrationRouteRequest(
			router,
			http.MethodPost,
			testutil.AppOrigin,
		)

		if recorder.Code != http.StatusCreated {
			t.Fatalf("Expected HTTP status 201, got %d", recorder.Code)
		}
	}

	recorder := sendRegistrationRouteRequest(
		router,
		http.MethodPost,
		testutil.AppOrigin,
	)

	assertRegistrationRouteError(
		t,
		recorder,
		http.StatusTooManyRequests,
		"rate_limit_exceeded",
	)

	if registrar.calls != 5 {
		t.Fatalf("Expected registrar calls to be 5, got %d", registrar.calls)
	}
}

func TestRegistrationRouteWrongMethod(t *testing.T) {
	methods := []string{
		http.MethodGet,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodHead,
		http.MethodOptions,
	}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			registrar := &fakeRegistrar{}
			router := testRouter(
				Registration(registrar, testutil.AppOrigin),
			)

			recorder := sendRegistrationRouteRequest(
				router,
				method,
				testutil.AppOrigin,
			)

			if recorder.Code != http.StatusMethodNotAllowed {
				t.Fatalf("Expected HTTP status 405, got %d", recorder.Code)
			}

			if registrar.calls != 0 {
				t.Fatalf(
					"Expected registrar calls to be 0, got %d",
					registrar.calls,
				)
			}
		})
	}
}

func TestRegistrationRouteUnavailable(t *testing.T) {
	router := testRouter(
		Registration(nil, testutil.AppOrigin),
	)

	recorder := sendRegistrationRouteRequest(
		router,
		http.MethodPost,
		testutil.AppOrigin,
	)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("Expected HTTP status 404, got %d", recorder.Code)
	}
}

func TestRegistrationRouteIndependentRateLimiter(t *testing.T) {
	installer := &fakeInstaller{}
	registrar := &fakeRegistrar{}

	router := testRouter(
		Setup(installer, testutil.AppOrigin),
		Registration(registrar, testutil.AppOrigin),
	)

	for range 5 {
		recorder := sendRegistrationRouteRequest(
			router,
			http.MethodPost,
			testutil.AppOrigin,
		)

		if recorder.Code != http.StatusCreated {
			t.Fatalf("Expected HTTP status 201, got %d", recorder.Code)
		}
	}

	recorder := sendRegistrationRouteRequest(
		router,
		http.MethodPost,
		testutil.AppOrigin,
	)

	assertRegistrationRouteError(
		t,
		recorder,
		http.StatusTooManyRequests,
		"rate_limit_exceeded",
	)

	setupBody := `{
		"setup_token": "example-setup-token",
		"username": "testowner",
		"email": "owner@example.com",
		"display_name": "Test Owner",
		"password": "SecurePassword123"
	}`

	for range 5 {
		request := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/setup",
			strings.NewReader(setupBody),
		)

		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Origin", testutil.AppOrigin)

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)

		if recorder.Code != http.StatusCreated {
			t.Fatalf(
				"Expected installation HTTP status 201, got %d",
				recorder.Code,
			)
		}
	}

	if registrar.calls != 5 {
		t.Fatalf("Expected registrar calls to be 5, got %d", registrar.calls)
	}

	if installer.calls != 5 {
		t.Fatalf("Expected installer calls to be 5, got %d", installer.calls)
	}
}

func TestRegistrationRouteRateLimitDoesNotAffectHealth(t *testing.T) {
	registrar := &fakeRegistrar{}
	router := testRouter(
		Health(),
		Registration(registrar, testutil.AppOrigin),
	)

	for range 5 {
		recorder := sendRegistrationRouteRequest(
			router,
			http.MethodPost,
			testutil.AppOrigin,
		)

		if recorder.Code != http.StatusCreated {
			t.Fatalf("Expected HTTP status 201, got %d", recorder.Code)
		}
	}

	recorder := sendRegistrationRouteRequest(
		router,
		http.MethodPost,
		testutil.AppOrigin,
	)

	assertRegistrationRouteError(
		t,
		recorder,
		http.StatusTooManyRequests,
		"rate_limit_exceeded",
	)

	healthRoutes := []string{
		"/health",
		"/api/v1/health",
	}

	for _, path := range healthRoutes {
		t.Run(path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, path, nil)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("Expected HTTP status 200, got %d", recorder.Code)
			}

			var response HealthResponse

			err := json.NewDecoder(recorder.Body).Decode(&response)

			if err != nil {
				t.Fatalf("Failed to decode health response: %v", err)
			}

			if response.Status != "ok" {
				t.Fatalf("Expected health status 'ok', got %v", response.Status)
			}
		})
	}
}

func sendRegistrationRouteRequest(
	router http.Handler,
	method string,
	origin string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(
		method,
		"/api/v1/auth/register",
		strings.NewReader(registrationRouteBody),
	)

	request.Header.Set("Content-Type", "application/json")

	if origin != "" {
		request.Header.Set("Origin", origin)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func assertRegistrationRouteHeaders(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) {
	t.Helper()

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf("Expected Content-Type application/json, got %v", contentType)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf("Expected Cache-Control no-store, got %v", cacheControl)
	}
}

func assertRegistrationRouteError(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
	expectedStatus int,
	expectedCode string,
) {
	t.Helper()

	if recorder.Code != expectedStatus {
		t.Fatalf(
			"Expected HTTP status %d, got %d",
			expectedStatus,
			recorder.Code,
		)
	}

	assertRegistrationRouteHeaders(t, recorder)

	var response httpapi.ErrorResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)

	if err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	if response.Code != expectedCode {
		t.Fatalf(
			"Expected error code '%v', got '%v'",
			expectedCode,
			response.Code,
		)
	}

	if response.Message == "" {
		t.Fatal("Expected a non-empty error message")
	}
}
