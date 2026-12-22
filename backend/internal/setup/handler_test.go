package setup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
)

type fakeInstaller struct {
	err      error
	calls    int
	received InstallationRequest
}

func (f *fakeInstaller) Install(
	ctx context.Context,
	request InstallationRequest,
) error {
	f.calls++
	f.received = request

	return f.err
}

func TestInstallHandlerServiceErrors(t *testing.T) {
	testCases := []struct {
		name           string
		serviceError   error
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "Already installed",
			serviceError:   ErrAlreadyInstalled,
			expectedStatus: http.StatusConflict,
			expectedCode:   "already_installed",
		},
		{
			name:           "Invalid setup token",
			serviceError:   ErrInvalidSetupToken,
			expectedStatus: http.StatusForbidden,
			expectedCode:   "invalid_setup_token",
		},
		{
			name:           "Invalid account details",
			serviceError:   ErrInvalidInstallationRequest,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   "validation_failed",
		},
		{
			name:           "Database error",
			serviceError:   errors.New("sensitive database error"),
			expectedStatus: http.StatusInternalServerError,
			expectedCode:   "internal_error",
		},
		{
			name:           "Wrapped error",
			serviceError:   fmt.Errorf("wrapped error: %w", ErrAlreadyInstalled),
			expectedStatus: http.StatusConflict,
			expectedCode:   "already_installed",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			installer := &fakeInstaller{
				err: tc.serviceError,
			}
			handler := NewHandler(installer)

			body := `{
		    "setup_token": "example-setup-token",
		    "username": "testowner",
		    "email": "owner@example.com",
		    "display_name": "Test Owner",
		    "password": "SecurePassword123"
			}`

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/setup",
				strings.NewReader(body),
			)

			request.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()

			handler.Install(recorder, request)

			if recorder.Code != tc.expectedStatus {
				t.Fatalf("Expected HTTP status code %d, got %d", tc.expectedStatus, recorder.Code)
			}

			if installer.calls != 1 {
				t.Fatalf("Expected installer calls to be 1, got %d", installer.calls)
			}

			contentType := recorder.Header().Get("Content-Type")

			if contentType != "application/json" {
				t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
			}

			cacheControl := recorder.Header().Get("Cache-Control")

			if cacheControl != "no-store" {
				t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
			}

			responseBody := recorder.Body.String()

			stringsToCheck := [3]string{
				"sensitive database error",
				"example-setup-token",
				"SecurePassword123",
			}

			for _, str := range stringsToCheck {
				if strings.Contains(responseBody, str) {
					t.Fatal("Body contains sensitive information")
				}
			}

			var response httpapi.ErrorResponse

			if err := json.Unmarshal([]byte(responseBody), &response); err != nil {
				t.Fatalf("Failed to decode response body: %v", err)
			}

			if response.Code != tc.expectedCode {
				t.Fatalf("Expected error code %q, got %q", tc.expectedCode, response.Code)
			}

			if response.Message == "" {
				t.Fatal("Expected a non-empty error message")
			}
		})
	}
}

func TestInstallHandlerInvalidRequest(t *testing.T) {
	testCases := []struct {
		name           string
		contentType    string
		body           string
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "Unsupported content type",
			contentType:    "text/plain",
			body:           `{}`,
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedCode:   "unsupported_media_type",
		},
		{
			name:           "Missing content type",
			contentType:    "",
			body:           `{}`,
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedCode:   "unsupported_media_type",
		},
		{
			name:           "Invalid content type",
			contentType:    "not-a-media-type",
			body:           `{}`,
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedCode:   "unsupported_media_type",
		},
		{
			name:           "Oversized request",
			contentType:    "application/json",
			body:           strings.Repeat("x", MaxInstallBodyBytes+1),
			expectedStatus: http.StatusRequestEntityTooLarge,
			expectedCode:   "request_too_large",
		},
		{
			name:           "Empty body",
			contentType:    "application/json",
			body:           "",
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
		{
			name:           "Malformed JSON",
			contentType:    "application/json",
			body:           `{"username":}`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
		{
			name:           "Unknown field",
			contentType:    "application/json",
			body:           `{"role_id":"administrator"}`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
		{
			name:           "JSON null",
			contentType:    "application/json",
			body:           `null`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
		{
			name:           "JSON array",
			contentType:    "application/json",
			body:           `[]`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
		{
			name:           "Invalid field type",
			contentType:    "application/json",
			body:           `{"username":123}`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
		{
			name:           "Multiple JSON objects",
			contentType:    "application/json",
			body:           `{} {}`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
		{
			name:           "Trailing invalid content",
			contentType:    "application/json",
			body:           `{} invalid`,
			expectedStatus: http.StatusBadRequest,
			expectedCode:   "invalid_request",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			installer := &fakeInstaller{}
			handler := NewHandler(installer)

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/setup",
				strings.NewReader(tc.body),
			)

			request.Header.Set("Content-Type", tc.contentType)

			recorder := httptest.NewRecorder()

			handler.Install(recorder, request)

			if installer.calls != 0 {
				t.Fatalf("Expected installer calls to be 0, got %d", installer.calls)
			}

			if recorder.Code != tc.expectedStatus {
				t.Fatalf("Expected HTTP status code %d, got %d", tc.expectedStatus, recorder.Code)
			}

			contentType := recorder.Header().Get("Content-Type")

			if contentType != "application/json" {
				t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
			}

			cacheControl := recorder.Header().Get("Cache-Control")

			if cacheControl != "no-store" {
				t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
			}

			var response httpapi.ErrorResponse

			err := json.NewDecoder(recorder.Body).Decode(&response)

			if err != nil {
				t.Fatalf("Failed to decode response body: %v", err)
			}

			if response.Message == "" {
				t.Fatal("Expected a non-empty error message")
			}

			if response.Code != tc.expectedCode {
				t.Fatalf("Expected code '%v', got '%v'", tc.expectedCode, response.Code)
			}
		})
	}
}

func TestInstallHandlerSuccess(t *testing.T) {
	installer := &fakeInstaller{}
	handler := NewHandler(installer)

	body := `{
    "setup_token": "example-setup-token",
    "username": "testowner",
    "email": "owner@example.com",
    "display_name": "Test Owner",
    "password": "SecurePassword123"
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/setup",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	handler.Install(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("Expected code %d, got %d", http.StatusCreated, recorder.Code)
	}

	if installer.calls != 1 {
		t.Fatalf("Expected 1 call, got %d", installer.calls)
	}

	if installer.received.SetupToken != "example-setup-token" {
		t.Fatalf("Received setup token doesn't match the sent token, got: %v", installer.received.SetupToken)
	}

	if installer.received.Username != "testowner" {
		t.Fatalf("Received username doesn't match the sent username, got: %v", installer.received.Username)
	}

	if installer.received.Email != "owner@example.com" {
		t.Fatalf("Received email doesn't match the sent email, got: %v", installer.received.Email)
	}

	if installer.received.DisplayName != "Test Owner" {
		t.Fatalf("Received display name doesn't match the sent display name, got: %v", installer.received.DisplayName)
	}

	if installer.received.Password != "SecurePassword123" {
		t.Fatalf("Received password doesn't match the sent password, got: %v", installer.received.Password)
	}

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
	}

	var response InstallHTTPResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)

	if err != nil {
		t.Fatalf("Failed to decode response body: %v", err)
	}

	if !response.Installed {
		t.Fatal("Expected the install to be successful")
	}
}
