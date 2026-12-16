package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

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

	router := newRouter()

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
