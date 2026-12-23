package instance

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
)

type fakeStatusProvider struct {
	status Status
	err    error
	calls  int
}

func (f *fakeStatusProvider) GetStatus(
	ctx context.Context,
) (Status, error) {
	f.calls++

	return f.status, f.err
}

func TestGetStatusHandlerSuccess(t *testing.T) {
	testCases := []struct {
		name   string
		status Status
	}{
		{
			name: "Installation incomplete",
			status: Status{
				Installed:           false,
				RegistrationEnabled: false,
			},
		},
		{
			name: "Registration disabled",
			status: Status{
				Installed:           true,
				RegistrationEnabled: false,
			},
		},
		{
			name: "Registration enabled",
			status: Status{
				Installed:           true,
				RegistrationEnabled: true,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			provider := &fakeStatusProvider{
				status: tc.status,
			}

			handler := NewHandler(provider)

			request := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/instance/status",
				nil,
			)

			recorder := httptest.NewRecorder()
			handler.GetStatus(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf(
					"Expected HTTP status 200, got %d",
					recorder.Code,
				)
			}

			if provider.calls != 1 {
				t.Fatalf(
					"Expected provider calls to be 1, got %d",
					provider.calls,
				)
			}

			assertStatusHandlerHeaders(t, recorder)

			var response map[string]bool

			decoder := json.NewDecoder(recorder.Body)

			err := decoder.Decode(&response)

			if err != nil {
				t.Fatalf("Failed to decode response JSON: %v", err)
			}

			if len(response) != 2 {
				t.Fatalf(
					"Expected exactly 2 response fields, got %d",
					len(response),
				)
			}

			installed, exists := response["installed"]

			if !exists {
				t.Fatal("Expected installed field to exist")
			}

			if installed != tc.status.Installed {
				t.Fatalf(
					"Expected installed to be %t, got %t",
					tc.status.Installed,
					installed,
				)
			}

			registrationEnabled, exists := response["registration_enabled"]

			if !exists {
				t.Fatal("Expected registration_enabled field to exist")
			}

			if registrationEnabled != tc.status.RegistrationEnabled {
				t.Fatalf(
					"Expected registration_enabled to be %t, got %t",
					tc.status.RegistrationEnabled,
					registrationEnabled,
				)
			}

			var extra any

			if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
				t.Fatal("Expected exactly one JSON response object")
			}
		})
	}
}

func TestGetStatusHandlerInternalError(t *testing.T) {
	provider := &fakeStatusProvider{
		err: errors.New("sensitive database error"),
	}

	handler := NewHandler(provider)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/instance/status",
		nil,
	)

	recorder := httptest.NewRecorder()
	handler.GetStatus(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("Expected HTTP status 500, got %d", recorder.Code)
	}

	if provider.calls != 1 {
		t.Fatalf(
			"Expected provider calls to be 1, got %d",
			provider.calls,
		)
	}

	assertStatusHandlerHeaders(t, recorder)

	body := recorder.Body.String()

	if strings.Contains(body, "sensitive database error") {
		t.Fatal("Response contains sensitive database information")
	}

	var response httpapi.ErrorResponse

	decoder := json.NewDecoder(recorder.Body)

	err := decoder.Decode(&response)

	if err != nil {
		t.Fatalf("Failed to decode response JSON: %v", err)
	}

	if response.Code != "internal_error" {
		t.Fatalf(
			"Expected error code 'internal_error', got '%v'",
			response.Code,
		)
	}

	if response.Message != "Unable to retrieve instance status." {
		t.Fatalf("Unexpected error message: %v", response.Message)
	}

	var extra any

	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatal("Expected exactly one JSON response object")
	}
}

func assertStatusHandlerHeaders(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) {
	t.Helper()

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf(
			"Expected Content-Type application/json, got %v",
			contentType,
		)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf(
			"Expected Cache-Control no-store, got %v",
			cacheControl,
		)
	}
}
