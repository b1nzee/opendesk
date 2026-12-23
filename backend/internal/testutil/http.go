package testutil

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
)

const AppOrigin = "http://localhost:8080"

func AssertResponseHeaders(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) {
	t.Helper()

	contentType := recorder.Header().Get("Content-Type")

	if contentType != "application/json" {
		t.Fatalf(
			"Expected Content-Type application/json, got %q",
			contentType,
		)
	}

	cacheControl := recorder.Header().Get("Cache-Control")

	if cacheControl != "no-store" {
		t.Fatalf(
			"Expected Cache-Control no-store, got %q",
			cacheControl,
		)
	}
}

func AssertErrorResponse(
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

	AssertResponseHeaders(t, recorder)

	var response httpapi.ErrorResponse

	err := json.Unmarshal(recorder.Body.Bytes(), &response)

	if err != nil {
		t.Fatalf("Failed to decode error response: %v", err)
	}

	if response.Code != expectedCode {
		t.Fatalf(
			"Expected error code %q, got %q",
			expectedCode,
			response.Code,
		)
	}

	if response.Message == "" {
		t.Fatal("Expected a non-empty error message")
	}
}
