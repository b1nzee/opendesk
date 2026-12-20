package setup

import (
	"errors"
	"testing"
)

func TestValidateInstallationRequest(t *testing.T) {
	validRequest := InstallationRequest{
		SetupToken:  "example-setup-token",
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	}

	testCases := []struct {
		name     string
		request  InstallationRequest
		expected error
	}{
		{
			name:     "Valid request",
			request:  validRequest,
			expected: nil,
		},
		{
			name: "Invalid username",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    "ab",
				Email:       validRequest.Email,
				DisplayName: validRequest.DisplayName,
				Password:    validRequest.Password,
			},
			expected: ErrInvalidInstallationRequest,
		},
		{
			name: "Invalid username containing spaces",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    "ab c",
				Email:       validRequest.Email,
				DisplayName: validRequest.DisplayName,
				Password:    validRequest.Password,
			},
			expected: ErrInvalidInstallationRequest,
		},
		{
			name: "Invalid email address",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    validRequest.Username,
				Email:       "test@example",
				DisplayName: validRequest.DisplayName,
				Password:    validRequest.Password,
			},
			expected: ErrInvalidInstallationRequest,
		},
		{
			name: "Empty display name",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    validRequest.Username,
				Email:       validRequest.Email,
				DisplayName: "",
				Password:    validRequest.Password,
			},
			expected: ErrInvalidInstallationRequest,
		},
		{
			name: "Password too short",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    validRequest.Username,
				Email:       validRequest.Email,
				DisplayName: validRequest.DisplayName,
				Password:    "Abc123",
			},
			expected: ErrInvalidInstallationRequest,
		},
		{
			name: "Password missing uppercase",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    validRequest.Username,
				Email:       validRequest.Email,
				DisplayName: validRequest.DisplayName,
				Password:    "missinguppercase123",
			},
			expected: ErrInvalidInstallationRequest,
		},
		{
			name: "Password missing lowercase",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    validRequest.Username,
				Email:       validRequest.Email,
				DisplayName: validRequest.DisplayName,
				Password:    "ABC123456",
			},
			expected: ErrInvalidInstallationRequest,
		},
		{
			name: "Password missing number",
			request: InstallationRequest{
				SetupToken:  validRequest.SetupToken,
				Username:    validRequest.Username,
				Email:       validRequest.Email,
				DisplayName: validRequest.DisplayName,
				Password:    "abcdABCD",
			},
			expected: ErrInvalidInstallationRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateInstallationRequest(tc.request)

			if !errors.Is(err, tc.expected) {
				t.Fatalf("Validation didn't match expected outcome. Got: %v, expected: %v", err, tc.expected)
			}
		})
	}
}
