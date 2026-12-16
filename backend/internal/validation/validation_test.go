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
