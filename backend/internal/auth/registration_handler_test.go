package auth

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

const validRegistrationBody = `{
	"username": "testcustomer",
	"email": "customer@example.com",
	"display_name": "Test Customer",
	"password": "SecurePassword123"
}`

type fakeRegistrar struct {
	err      error
	calls    int
	received RegistrationRequest
}

func (f *fakeRegistrar) Register(
	ctx context.Context,
	request RegistrationRequest,
) error {
	f.calls++
	f.received = request

	return f.err
}

func TestRegistrationHandlerSuccess(t *testing.T) {
	registrar := &fakeRegistrar{}
	handler := NewRegistrationHandler(registrar)

	recorder := sendRegistrationHandlerRequest(
		handler,
		"application/json",
		validRegistrationBody,
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"Expected HTTP status %d, got %d",
			http.StatusCreated,
			recorder.Code,
		)
	}

	if registrar.calls != 1 {
		t.Fatalf("Expected registrar calls to be 1, got %d", registrar.calls)
	}

	expectedRequest := RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	if registrar.received != expectedRequest {
		t.Fatal("Expected received registration request to match submitted request")
	}

	assertRegistrationHandlerHeaders(t, recorder)

	var response RegistrationHTTPResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)

	if err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	if !response.Registered {
		t.Fatal("Expected registration to be successful")
	}
}

func TestRegistrationHandlerInvalidRequest(t *testing.T) {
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
			body:           validRegistrationBody,
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedCode:   "unsupported_media_type",
		},
		{
			name:           "Missing content type",
			body:           validRegistrationBody,
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedCode:   "unsupported_media_type",
		},
		{
			name:           "Invalid content type",
			contentType:    "not-a-media-type",
			body:           validRegistrationBody,
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedCode:   "unsupported_media_type",
		},
		{
			name:           "Oversized request",
			contentType:    "application/json",
			body:           strings.Repeat("x", MaxRegistrationBodyBytes+1),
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
			name:           "Whitespace body",
			contentType:    "application/json",
			body:           "   ",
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
			body:           `{"unexpected":"value"}`,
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
			name:           "JSON string",
			contentType:    "application/json",
			body:           `"testcustomer"`,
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
			registrar := &fakeRegistrar{}
			handler := NewRegistrationHandler(registrar)

			recorder := sendRegistrationHandlerRequest(
				handler,
				tc.contentType,
				tc.body,
			)

			assertRegistrationHandlerError(
				t,
				recorder,
				tc.expectedStatus,
				tc.expectedCode,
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

func TestRegistrationHandlerRejectsPrivilegedFields(t *testing.T) {
	testCases := []struct {
		name  string
		field string
		value string
	}{
		{
			name:  "Role ID",
			field: "role_id",
			value: `"11111111-1111-4111-8111-111111111111"`,
		},
		{
			name:  "Role",
			field: "role",
			value: `"super-administrator"`,
		},
		{
			name:  "Permissions",
			field: "permissions",
			value: `["users.manage"]`,
		},
		{
			name:  "Account state",
			field: "state",
			value: `"active"`,
		},
		{
			name:  "Verification timestamp",
			field: "verified_at",
			value: `"2026-12-21T12:00:00Z"`,
		},
		{
			name:  "User ID",
			field: "id",
			value: `"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"`,
		},
		{
			name:  "Password hash",
			field: "password_hash",
			value: `"custom-password-hash"`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			registrar := &fakeRegistrar{}
			handler := NewRegistrationHandler(registrar)

			body := fmt.Sprintf(
				`%s, "%s": %s}`,
				strings.TrimSuffix(validRegistrationBody, "}"),
				tc.field,
				tc.value,
			)

			recorder := sendRegistrationHandlerRequest(
				handler,
				"application/json",
				body,
			)

			assertRegistrationHandlerError(
				t,
				recorder,
				http.StatusBadRequest,
				"invalid_request",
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

func TestRegistrationHandlerServiceErrors(t *testing.T) {
	testCases := []struct {
		name           string
		serviceError   error
		expectedStatus int
		expectedCode   string
	}{
		{
			name:           "Invalid registration request",
			serviceError:   ErrInvalidRegistrationRequest,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedCode:   "validation_failed",
		},
		{
			name:           "Registration disabled",
			serviceError:   ErrRegistrationDisabled,
			expectedStatus: http.StatusForbidden,
			expectedCode:   "registration_disabled",
		},
		{
			name:           "Installation incomplete",
			serviceError:   ErrInstallationIncomplete,
			expectedStatus: http.StatusConflict,
			expectedCode:   "installation_incomplete",
		},
		{
			name:           "Duplicate username",
			serviceError:   ErrUsernameTaken,
			expectedStatus: http.StatusConflict,
			expectedCode:   "account_conflict",
		},
		{
			name:           "Duplicate email",
			serviceError:   ErrEmailTaken,
			expectedStatus: http.StatusConflict,
			expectedCode:   "account_conflict",
		},
		{
			name:           "Unexpected database error",
			serviceError:   errors.New("sensitive database error"),
			expectedStatus: http.StatusInternalServerError,
			expectedCode:   "internal_error",
		},
		{
			name:           "Wrapped service error",
			serviceError:   fmt.Errorf("wrapped error: %w", ErrUsernameTaken),
			expectedStatus: http.StatusConflict,
			expectedCode:   "account_conflict",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			registrar := &fakeRegistrar{
				err: tc.serviceError,
			}

			handler := NewRegistrationHandler(registrar)

			recorder := sendRegistrationHandlerRequest(
				handler,
				"application/json",
				validRegistrationBody,
			)

			responseBody := recorder.Body.String()

			assertRegistrationHandlerError(
				t,
				recorder,
				tc.expectedStatus,
				tc.expectedCode,
			)

			if registrar.calls != 1 {
				t.Fatalf(
					"Expected registrar calls to be 1, got %d",
					registrar.calls,
				)
			}

			sensitiveValues := []string{
				"sensitive database error",
				"wrapped error",
				"testcustomer",
				"customer@example.com",
				"SecurePassword123",
			}

			for _, value := range sensitiveValues {
				if strings.Contains(responseBody, value) {
					t.Fatal("Response body contains sensitive information")
				}
			}
		})
	}
}

func TestRegistrationHandlerBodySizeBoundary(t *testing.T) {
	testCases := []struct {
		name           string
		size           int
		expectedStatus int
		expectedCalls  int
	}{
		{
			name:           "Below maximum size",
			size:           MaxRegistrationBodyBytes - 1,
			expectedStatus: http.StatusCreated,
			expectedCalls:  1,
		},
		{
			name:           "Maximum size",
			size:           MaxRegistrationBodyBytes,
			expectedStatus: http.StatusCreated,
			expectedCalls:  1,
		},
		{
			name:           "Above maximum size",
			size:           MaxRegistrationBodyBytes + 1,
			expectedStatus: http.StatusRequestEntityTooLarge,
			expectedCalls:  0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			registrar := &fakeRegistrar{}
			handler := NewRegistrationHandler(registrar)

			body := validRegistrationBody + strings.Repeat(
				" ",
				tc.size-len(validRegistrationBody),
			)

			recorder := sendRegistrationHandlerRequest(
				handler,
				"application/json",
				body,
			)

			if recorder.Code != tc.expectedStatus {
				t.Fatalf(
					"Expected HTTP status %d, got %d",
					tc.expectedStatus,
					recorder.Code,
				)
			}

			if registrar.calls != tc.expectedCalls {
				t.Fatalf(
					"Expected registrar calls to be %d, got %d",
					tc.expectedCalls,
					registrar.calls,
				)
			}

			assertRegistrationHandlerHeaders(t, recorder)
		})
	}
}

func TestRegistrationHandlerContentTypeWithCharset(t *testing.T) {
	registrar := &fakeRegistrar{}
	handler := NewRegistrationHandler(registrar)

	recorder := sendRegistrationHandlerRequest(
		handler,
		"application/json; charset=utf-8",
		validRegistrationBody,
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"Expected HTTP status %d, got %d",
			http.StatusCreated,
			recorder.Code,
		)
	}

	if registrar.calls != 1 {
		t.Fatalf("Expected registrar calls to be 1, got %d", registrar.calls)
	}

	assertRegistrationHandlerHeaders(t, recorder)
}

func TestRegistrationHandlerDuplicateResponsesMatch(t *testing.T) {
	usernameHandler := NewRegistrationHandler(&fakeRegistrar{
		err: ErrUsernameTaken,
	})

	emailHandler := NewRegistrationHandler(&fakeRegistrar{
		err: ErrEmailTaken,
	})

	usernameResponse := sendRegistrationHandlerRequest(
		usernameHandler,
		"application/json",
		validRegistrationBody,
	)

	emailResponse := sendRegistrationHandlerRequest(
		emailHandler,
		"application/json",
		validRegistrationBody,
	)

	if usernameResponse.Code != http.StatusConflict {
		t.Fatalf("Expected HTTP status 409, got %d", usernameResponse.Code)
	}

	if emailResponse.Code != http.StatusConflict {
		t.Fatalf("Expected HTTP status 409, got %d", emailResponse.Code)
	}

	if usernameResponse.Body.String() != emailResponse.Body.String() {
		t.Fatal("Expected duplicate username and email responses to be identical")
	}
}

func sendRegistrationHandlerRequest(
	handler *RegistrationHandler,
	contentType string,
	body string,
) *httptest.ResponseRecorder {
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/register",
		strings.NewReader(body),
	)

	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	recorder := httptest.NewRecorder()

	handler.Register(recorder, request)

	return recorder
}

func assertRegistrationHandlerHeaders(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) {
	t.Helper()

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf(
			"Expected Content-Type to be application/json, got %v",
			contentType,
		)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf(
			"Expected Cache-Control to be no-store, got %v",
			cacheControl,
		)
	}
}

func assertRegistrationHandlerError(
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

	assertRegistrationHandlerHeaders(t, recorder)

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
