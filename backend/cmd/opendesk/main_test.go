package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
	"github.com/b1nzee/opendesk/backend/internal/setup"
)

type fakeInstaller struct {
	calls    int
	received setup.InstallationRequest
	err      error
}

func (f *fakeInstaller) Install(
	ctx context.Context,
	request setup.InstallationRequest,
) error {
	f.calls++
	f.received = request

	return f.err
}

func TestSetupRouteDisabled(t *testing.T) {
	router := newRouter(nil, nil, "")

	body := `{
    "setup_token": "example-setup-token",
    "username": "testowner",
    "email": "owner@example.com",
    "display_name": "Test Owner",
    "password": "SecurePassword123"
	}`

	request := httptest.NewRequest(http.MethodPost, "/api/v1/setup", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:8080")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	response := recorder.Result()

	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("Expected HTTP status 404, got %d", response.StatusCode)
	}
}

func TestSetupRouteWrongMethod(t *testing.T) {
	testCases := []struct {
		name   string
		method string
	}{
		{
			name:   "Method GET",
			method: http.MethodGet,
		},
		{
			name:   "Method PUT",
			method: http.MethodPut,
		},
		{
			name:   "Method PATCH",
			method: http.MethodPatch,
		},
		{
			name:   "Method DELETE",
			method: http.MethodDelete,
		},
		{
			name:   "Method HEAD",
			method: http.MethodHead,
		},
		{
			name:   "Method OPTIONS",
			method: http.MethodOptions,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			installer := &fakeInstaller{}
			router := newRouter(installer, nil, "http://localhost:8080")

			body := `{
		    "setup_token": "example-setup-token",
		    "username": "testowner",
		    "email": "owner@example.com",
		    "display_name": "Test Owner",
		    "password": "SecurePassword123"
			}`

			request := httptest.NewRequest(tc.method, "/api/v1/setup", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Origin", "http://localhost:8080")

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			response := recorder.Result()

			if response.StatusCode != http.StatusMethodNotAllowed {
				t.Fatalf("Expected HTTP status 405, got %d", response.StatusCode)
			}

			if installer.calls != 0 {
				t.Fatalf("Expected installer calls to be 0, got %d", installer.calls)
			}
		})
	}
}

func TestSetupRouteRateLimited(t *testing.T) {
	installer := &fakeInstaller{}
	router := newRouter(installer, nil, "http://localhost:8080")

	expectedStatuses := []int{
		http.StatusCreated,
		http.StatusCreated,
		http.StatusCreated,
		http.StatusCreated,
		http.StatusCreated,
		http.StatusTooManyRequests,
		http.StatusTooManyRequests,
	}

	body := `{
    "setup_token": "example-setup-token",
    "username": "testowner",
    "email": "owner@example.com",
    "display_name": "Test Owner",
    "password": "SecurePassword123"
	}`

	for _, expectedStatus := range expectedStatuses {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/setup", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Origin", "http://localhost:8080")

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)

		response := recorder.Result()

		if response.StatusCode != expectedStatus {
			t.Fatalf("Expected HTTP status %d, got %d", expectedStatus, response.StatusCode)
		}

		if response.StatusCode == http.StatusTooManyRequests {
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

			if data.Code != "rate_limit_exceeded" {
				t.Fatalf("Expected returned status code to be 'rate_limit_exceeded', got %v", data.Code)
			}

			if data.Message == "" {
				t.Fatal("Expected a non-empty message")
			}
		}
	}

	if installer.calls != 5 {
		t.Fatalf("Expected installer calls to be 5, got %d", installer.calls)
	}
}

func TestSetupRouteInvalidOrigin(t *testing.T) {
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			installer := &fakeInstaller{}
			router := newRouter(installer, nil, "http://localhost:8080")

			body := `{
		    "setup_token": "example-setup-token",
		    "username": "testowner",
		    "email": "owner@example.com",
		    "display_name": "Test Owner",
		    "password": "SecurePassword123"
			}`

			request := httptest.NewRequest(http.MethodPost, "/api/v1/setup", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")

			if tc.origin != "" {
				request.Header.Set("Origin", tc.origin)
			}

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			response := recorder.Result()
			defer response.Body.Close()

			if response.StatusCode != http.StatusForbidden {
				t.Fatalf("Expected HTTP status 403, got %d", response.StatusCode)
			}

			if installer.calls != 0 {
				t.Fatalf("Expected installer calls to be 0, got %d", installer.calls)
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

			if data.Code != "invalid_origin" {
				t.Fatalf("Expected returned status code to be 'invalid_origin', got %v", data.Code)
			}

			if data.Message == "" {
				t.Fatal("Expected a non-empty message")
			}
		})
	}
}

func TestSetupRouteSuccess(t *testing.T) {
	installer := &fakeInstaller{}
	router := newRouter(installer, nil, "http://localhost:8080")

	body := `{
    "setup_token": "example-setup-token",
    "username": "testowner",
    "email": "owner@example.com",
    "display_name": "Test Owner",
    "password": "SecurePassword123"
	}`

	request := httptest.NewRequest(http.MethodPost, "/api/v1/setup", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:8080")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("Expected HTTP status 201, got %d", response.StatusCode)
	}

	if installer.calls != 1 {
		t.Fatalf("Expected installer calls to be 1, got %d", installer.calls)
	}

	if installer.received.SetupToken != "example-setup-token" {
		t.Fatalf(
			"Expected installer received SetupToken to be 'example-setup-token', got '%v'",
			installer.received.SetupToken,
		)
	}

	if installer.received.Username != "testowner" {
		t.Fatalf(
			"Expected installer received Username to be 'testowner', got '%v'",
			installer.received.Username,
		)
	}

	if installer.received.Email != "owner@example.com" {
		t.Fatalf(
			"Expected installer received Email to be 'owner@example.com', got '%v'",
			installer.received.Email,
		)
	}

	if installer.received.DisplayName != "Test Owner" {
		t.Fatalf(
			"Expected installer received Display Name to be 'Test Owner', got '%v'",
			installer.received.DisplayName,
		)
	}

	if installer.received.Password != "SecurePassword123" {
		t.Fatalf(
			"Expected installer received Password to be 'SecurePassword123', got '%v'",
			installer.received.Password,
		)
	}

	var data setup.InstallHTTPResponse

	err := json.NewDecoder(response.Body).Decode(&data)

	if err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
	}

	if !data.Installed {
		t.Fatal("Expected installation to be successful")
	}
}

func TestHealthEndpoints(t *testing.T) {
	testCases := []struct {
		endpoint       string
		statusCode     int
		contentType    string
		expectedStatus string
	}{
		{
			endpoint:       "/health",
			statusCode:     http.StatusOK,
			contentType:    "application/json",
			expectedStatus: "ok",
		},
		{
			endpoint:       "/api/v1/health",
			statusCode:     http.StatusOK,
			contentType:    "application/json",
			expectedStatus: "ok",
		},
	}

	router := newRouter(nil, nil, "")

	for _, tc := range testCases {
		t.Run(tc.endpoint, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tc.endpoint, nil)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			response := recorder.Result()
			defer response.Body.Close()

			var body HealthResponse

			err := json.NewDecoder(response.Body).Decode(&body)

			if err != nil {
				t.Fatalf("Failed to decode response JSON: %v", err)
			}

			if response.StatusCode != tc.statusCode {
				t.Errorf("http status code is %v; expected %v", response.StatusCode, tc.statusCode)
			}

			contentType := response.Header.Get("content-type")
			if contentType != tc.contentType {
				t.Errorf("Content-Type = %q; expected %q", contentType, tc.contentType)
			}

			if body.Status != tc.expectedStatus {
				t.Errorf("Health status = %q; expected %q", body.Status, tc.expectedStatus)
			}
		})
	}
}
