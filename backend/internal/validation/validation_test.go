package validation

import (
	"strings"
	"testing"
)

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
			name:     "Below minimum length",
			input:    "Aa1" + strings.Repeat("a", 4),
			expected: false,
		},
		{
			name:     "Minimum length",
			input:    "Aa1" + strings.Repeat("a", 5),
			expected: true,
		},
		{
			name:     "Above minimum length",
			input:    "Aa1" + strings.Repeat("a", 6),
			expected: true,
		},
		{
			name:     "Below maximum length",
			input:    "Aa1" + strings.Repeat("a", 124),
			expected: true,
		},
		{
			name:     "Maximum length",
			input:    "Aa1" + strings.Repeat("a", 125),
			expected: true,
		},
		{
			name:     "Above maximum length",
			input:    "Aa1" + strings.Repeat("a", 126),
			expected: false,
		},
		{
			name:     "Unicode password below minimum length",
			input:    "Aa1ééé",
			expected: false,
		},
		{
			name:     "Unicode password at minimum length",
			input:    "Aa1ééééé",
			expected: true,
		},
		{
			name:     "Valid password",
			input:    "SecurePassword123",
			expected: true,
		},
		{
			name:     "Empty password",
			input:    "",
			expected: false,
		},
		{
			name:     "Missing uppercase",
			input:    "securepassword123",
			expected: false,
		},
		{
			name:     "Missing lowercase",
			input:    "SECUREPASSWORD123",
			expected: false,
		},
		{
			name:     "Missing number",
			input:    "SecurePassword",
			expected: false,
		},
		{
			name:     "Only numbers",
			input:    "1234567890",
			expected: false,
		},
		{
			name:     "Only whitespace",
			input:    "        ",
			expected: false,
		},
		{
			name:     "Only special characters",
			input:    "!@#$%^&*",
			expected: false,
		},
		{
			name:     "Contains special characters",
			input:    "SecurePassword123!@#",
			expected: true,
		},
		{
			name:     "Contains spaces",
			input:    "My Secure Password 123",
			expected: true,
		},
		{
			name:     "Contains leading and trailing spaces",
			input:    " SecurePassword123 ",
			expected: true,
		},
		{
			name:     "Contains Unicode lowercase",
			input:    "PASSWORD123é",
			expected: true,
		},
		{
			name:     "Contains Unicode uppercase",
			input:    "password123É",
			expected: true,
		},
		{
			name:     "Contains Unicode digit",
			input:    "SecurePassword١",
			expected: true,
		},
		{
			name:     "Contains emoji",
			input:    "SecurePassword123😀",
			expected: true,
		},
		{
			name:     "Unicode password at maximum length",
			input:    "Aa1" + strings.Repeat("é", 125),
			expected: true,
		},
		{
			name:     "Unicode password above maximum length",
			input:    "Aa1" + strings.Repeat("é", 126),
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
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
