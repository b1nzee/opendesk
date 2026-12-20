package validation

import "testing"

func TestIsValidUsername(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			input:    "connor",
			expected: true,
		},
		{
			input:    "user_123",
			expected: true,
		},
		{
			input:    "AB",
			expected: false,
		},
		{
			input:    "abc",
			expected: true,
		},
		{
			input:    "user name",
			expected: false,
		},
		{
			input:    "user-name",
			expected: false,
		},
		{
			input:    "",
			expected: false,
		},
		{
			input:    "YVrcN8sAEPSHkrpWfzCnpUHUKmfXKEXl3",
			expected: false,
		},
		{
			input:    "pvaRKAWKQBpPd9S3WR6rdK4fU3NtMtNR",
			expected: true,
		},
		{
			input:    "CONNOR",
			expected: true,
		},
		{
			input:    "user_name",
			expected: true,
		},
		{
			input:    "café",
			expected: false,
		},
		{
			input:    "user@123",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			out := IsValidUsername(tc.input)

			if out != tc.expected {
				t.Errorf(
					"IsValidUsername(%q) = %t; expected %t",
					tc.input,
					out,
					tc.expected,
				)
			}
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			input:    "connor@example.com",
			expected: true,
		},
		{
			input:    "contact@b1nzee.me",
			expected: true,
		},
		{
			input:    "testgmail.com",
			expected: false,
		},
		{
			input:    "@test@gmail.com",
			expected: false,
		},
		{
			input:    "testing",
			expected: false,
		},
		{
			input:    "testing@gmailcom",
			expected: false,
		},
		{
			input:    "test.ing@gmailcom",
			expected: false,
		},
		{
			input:    "",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			out := IsValidEmail(tc.input)

			if out != tc.expected {
				t.Errorf(
					"IsValidEmail(%q) = %t; expected %t",
					tc.input,
					out,
					tc.expected,
				)
			}
		})
	}
}

func TestIsValidDisplayName(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			input:    "Connor B",
			expected: true,
		},
		{
			input:    "00HWlDVw2hPPjjpWeCS2O0cubSFydAv2SpfF60LRe221tf0gpg",
			expected: true,
		},
		{
			input:    "fAepB8K0DXHA82MDvzQEFmmtIiQa9sLHS5zXn6vkOaMBOkIAEDP",
			expected: false,
		},
		{
			input:    "a",
			expected: false,
		},
		{
			input:    "",
			expected: false,
		},
		{
			input:    "abc",
			expected: true,
		},
		{
			input:    "@ testing",
			expected: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			out := IsValidDisplayName(tc.input)

			if out != tc.expected {
				t.Errorf(
					"IsValidDisplayName(%q) = %t; expected %t",
					tc.input,
					out,
					tc.expected,
				)
			}
		})
	}
}

func TestIsValidPassword(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			input:    "Apples123",
			expected: true,
		},
		{
			input:    "00HWlDVw2hPPjjpWeCS2O0cubSFydAv2SpfF60LRe221tf0gpg",
			expected: true,
		},
		{
			input:    "apples",
			expected: false,
		},
		{
			input:    "spiderss",
			expected: false,
		},
		{
			input:    "spider123",
			expected: false,
		},
		{
			input:    "",
			expected: false,
		},
		{
			input:    "App!es123",
			expected: true,
		},
		{
			input:    "Spidersss",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			out := IsValidPassword(tc.input)

			if out != tc.expected {
				t.Errorf(
					"IsValidPassword(%q) = %t; expected %t",
					tc.input,
					out,
					tc.expected,
				)
			}
		})
	}
}
