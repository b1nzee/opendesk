package routes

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

	router := testRouter(Health())

	for _, tc := range testCases {
		t.Run(tc.endpoint, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tc.endpoint, nil)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			response := recorder.Result()
			defer response.Body.Close()

			if response.StatusCode != http.StatusOK {
				t.Fatalf(
					"Expected HTTP status 200, got %d",
					response.StatusCode,
				)
			}

			var data HealthResponse

			err := json.NewDecoder(response.Body).Decode(&data)

			if err != nil {
				t.Fatalf("Failed to decode response JSON: %v", err)
			}

			contentType := response.Header.Get("content-type")
			if contentType != tc.contentType {
				t.Errorf("Content-Type = %q; expected %q", contentType, tc.contentType)
			}

			if data.Status != tc.expectedStatus {
				t.Errorf("Health status = %q; expected %q", data.Status, tc.expectedStatus)
			}
		})
	}
}
