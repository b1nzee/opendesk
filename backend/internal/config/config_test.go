package config

import "testing"

func TestValidateAppOrigin(t *testing.T) {
	testCases := []struct {
		name          string
		origin        string
		expectedError bool
	}{
		{
			name:          "Empty origin",
			origin:        "",
			expectedError: false,
		},
		{
			name:          "Valid HTTP",
			origin:        "http://localhost:8080",
			expectedError: false,
		},
		{
			name:          "Valid HTTPS",
			origin:        "https://support.example.com",
			expectedError: false,
		},
		{
			name:          "Valid IPv4",
			origin:        "http://127.0.0.1:8080",
			expectedError: false,
		},
		{
			name:          "Valid IPv6",
			origin:        "http://[::1]:8080",
			expectedError: false,
		},
		{
			name:          "Missing scheme",
			origin:        "support.example.com",
			expectedError: true,
		},
		{
			name:          "Missing hostname",
			origin:        "https://",
			expectedError: true,
		},
		{
			name:          "Unsupported scheme",
			origin:        "ftp://example.com",
			expectedError: true,
		},
		{
			name:          "Malformed URL",
			origin:        "https://exa mple.com",
			expectedError: true,
		},
		{
			name:          "Trailing slash",
			origin:        "https://example.com/",
			expectedError: true,
		},
		{
			name:          "Contains path",
			origin:        "https://example.com/setup",
			expectedError: true,
		},
		{
			name:          "Contains query",
			origin:        "https://example.com?foo=bar",
			expectedError: true,
		},
		{
			name:          "Empty query",
			origin:        "https://example.com?",
			expectedError: true,
		},
		{
			name:          "Malformed query",
			origin:        "https://example.com?foo=%ZZ",
			expectedError: true,
		},
		{
			name:          "Contains credentials",
			origin:        "https://user:pass@example.com",
			expectedError: true,
		},
		{
			name:          "Contains fragment",
			origin:        "https://example.com#setup",
			expectedError: true,
		},
		{
			name:          "Empty fragment",
			origin:        "https://example.com#",
			expectedError: true,
		},
		{
			name:          "Null origin",
			origin:        "null",
			expectedError: true,
		},
		{
			name:          "Whitespace origin",
			origin:        "   ",
			expectedError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateAppOrigin(tc.origin)

			if (err != nil) != tc.expectedError {
				t.Fatalf("Expected error presence %t, got error: %v", tc.expectedError, err)
			}
		})
	}
}
