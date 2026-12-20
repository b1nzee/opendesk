package setup

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/time/rate"
)

func TestRateLimitSetup(t *testing.T) {
	limiter := rate.NewLimiter(0, 2)

	calls := 0

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
	})

	handler := RateLimiterSetup(limiter)(next)

	expectedStatuses := []int{
		http.StatusOK,
		http.StatusOK,
		http.StatusTooManyRequests,
		http.StatusTooManyRequests,
	}

	for _, expectedStatus := range expectedStatuses {
		request := httptest.NewRequest(
			http.MethodPost,
			"/api/v1/setup",
			nil,
		)

		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, request)

		if recorder.Code != expectedStatus {
			t.Fatalf("Expected HTTP status code %d, got %d", expectedStatus, recorder.Code)
		}

		if recorder.Code != http.StatusOK {
			contentType := recorder.Header().Get("Content-Type")

			if contentType != "application/json" {
				t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
			}

			cacheControl := recorder.Header().Get("Cache-Control")

			if cacheControl != "no-store" {
				t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
			}

			var response ErrorResponse

			err := json.NewDecoder(recorder.Body).Decode(&response)

			if err != nil {
				t.Fatalf("Failed to decode response body: %v", err)
			}

			if response.Message == "" {
				t.Fatal("Expected a non-empty error message")
			}

			if response.Code != "rate_limit_exceeded" {
				t.Fatalf("Expected code 'rate_limit_exceeded', got '%v'", response.Code)
			}
		}
	}

	if calls != 2 {
		t.Fatalf("Expected 2 calls, got %d", calls)
	}
}

func TestRequireSetupOrigin(t *testing.T) {
	testCases := []struct {
		name           string
		allowedOrigin  string
		origins        []string
		expectedStatus int
		expectedCalls  int
	}{
		{
			name:           "Valid origin",
			allowedOrigin:  "http://localhost:8080",
			origins:        []string{"http://localhost:8080"},
			expectedStatus: http.StatusOK,
			expectedCalls:  1,
		},
		{
			name:           "Incorrect origin",
			allowedOrigin:  "http://localhost:8080",
			origins:        []string{"https://example.com"},
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
		{
			name:           "Incorrect scheme",
			allowedOrigin:  "http://localhost:8080",
			origins:        []string{"https://localhost:8080"},
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
		{
			name:           "Incorrect port",
			allowedOrigin:  "http://localhost:8080",
			origins:        []string{"http://localhost:3000"},
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
		{
			name:           "Missing origin",
			allowedOrigin:  "http://localhost:8080",
			origins:        nil,
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
		{
			name:           "Empty origin",
			allowedOrigin:  "http://localhost:8080",
			origins:        []string{""},
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
		{
			name:           "Null origin",
			allowedOrigin:  "http://localhost:8080",
			origins:        []string{"null"},
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
		{
			name:           "Multiple origins",
			allowedOrigin:  "http://localhost:8080",
			origins:        []string{"http://localhost:8080", "https://example.com"},
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
		{
			name:           "Empty allowed origin",
			allowedOrigin:  "",
			origins:        []string{"http://localhost:8080"},
			expectedStatus: http.StatusForbidden,
			expectedCalls:  0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(http.StatusOK)
			})

			handler := RequireSetupOrigin(tc.allowedOrigin)(next)

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/setup",
				nil,
			)

			for _, origin := range tc.origins {
				request.Header.Add("Origin", origin)
			}

			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			if recorder.Code != tc.expectedStatus {
				t.Fatalf("Expected HTTP status code %d, got %d", tc.expectedStatus, recorder.Code)
			}

			if calls != tc.expectedCalls {
				t.Fatalf("Expected install calls to be %d, got %d", tc.expectedCalls, calls)
			}

			if tc.expectedStatus == http.StatusForbidden {
				contentType := recorder.Header().Get("Content-Type")

				if contentType != "application/json" {
					t.Fatalf("Expected response Content-Type to be application/json, got: %v", contentType)
				}

				cacheControl := recorder.Header().Get("Cache-Control")

				if cacheControl != "no-store" {
					t.Fatalf("Expected response Cache-Control to be no-store, got %v", cacheControl)
				}

				var response ErrorResponse

				err := json.NewDecoder(recorder.Body).Decode(&response)

				if err != nil {
					t.Fatalf("Failed to decode response body: %v", err)
				}

				if response.Message == "" {
					t.Fatal("Expected a non-empty error message")
				}

				if response.Code != "invalid_origin" {
					t.Fatalf("Expected code 'invalid_origin', got '%v'", response.Code)
				}
			}
		})
	}
}
