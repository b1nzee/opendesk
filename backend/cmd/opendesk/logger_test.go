package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/b1nzee/opendesk/backend/internal/routes"
)

func TestRequestLoggerDoesNotExposeSensitiveInformation(t *testing.T) {
	var logs bytes.Buffer

	originalOutput := log.Writer()
	log.SetOutput(&logs)

	t.Cleanup(func() {
		log.SetOutput(originalOutput)
	})

	installer := &fakeInstaller{}
	router := newRouter(
		routes.Setup(installer, "http://localhost:8080"),
	)

	body := `{
		"setup_token": "sensitive-setup-token",
		"username": "testowner",
		"email": "owner@example.com",
		"display_name": "Test Owner",
		"password": "SensitivePassword123"
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/setup?token=sensitive-query-token",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", "http://localhost:8080")
	request.Header.Set("Authorization", "Bearer sensitive-auth-token")
	request.Header.Set("Cookie", "session=sensitive-session-cookie")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"Expected HTTP status %d, got %d",
			http.StatusCreated,
			recorder.Code,
		)
	}

	if installer.calls != 1 {
		t.Fatalf("Expected 1 installer call, got %d", installer.calls)
	}

	output := logs.String()

	expectedFields := []string{
		`method="POST"`,
		`route="/api/v1/setup"`,
		"status=201",
		"duration=",
	}

	for _, field := range expectedFields {
		if !strings.Contains(output, field) {
			t.Errorf("Expected log output to contain %q", field)
		}
	}

	sensitiveValues := []string{
		"sensitive-setup-token",
		"SensitivePassword123",
		"sensitive-query-token",
		"sensitive-auth-token",
		"sensitive-session-cookie",
		"owner@example.com",
	}

	for _, value := range sensitiveValues {
		if strings.Contains(output, value) {
			t.Error("Request log contains sensitive information")
		}
	}
}
