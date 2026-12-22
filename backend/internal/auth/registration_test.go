package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateRegistrationRequest(t *testing.T) {
	validRequest := RegistrationRequest{
		Username:    "testcustomer",
		Email:       "customer@example.com",
		DisplayName: "Test Customer",
		Password:    "SecurePassword123",
	}

	testCases := []struct {
		name     string
		modify   func(*RegistrationRequest)
		expected error
	}{
		{
			name:     "Valid request",
			modify:   func(request *RegistrationRequest) {},
			expected: nil,
		},
		{
			name: "Invalid username",
			modify: func(request *RegistrationRequest) {
				request.Username = "ab"
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Empty username",
			modify: func(request *RegistrationRequest) {
				request.Username = ""
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Invalid email",
			modify: func(request *RegistrationRequest) {
				request.Email = "customer@example"
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Empty email",
			modify: func(request *RegistrationRequest) {
				request.Email = ""
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Invalid display name",
			modify: func(request *RegistrationRequest) {
				request.DisplayName = "ab"
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Empty display name",
			modify: func(request *RegistrationRequest) {
				request.DisplayName = ""
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Invalid password",
			modify: func(request *RegistrationRequest) {
				request.Password = "abc"
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Empty password",
			modify: func(request *RegistrationRequest) {
				request.Password = ""
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Password exceeding maximum length",
			modify: func(request *RegistrationRequest) {
				request.Password = "Aa1" + strings.Repeat("a", 126)
			},
			expected: ErrInvalidRegistrationRequest,
		},
		{
			name: "Username containing spaces",
			modify: func(request *RegistrationRequest) {
				request.Username = "Test Customer"
			},
			expected: ErrInvalidRegistrationRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := validRequest
			tc.modify(&request)

			err := ValidateRegistrationRequest(request)

			if !errors.Is(err, tc.expected) {
				t.Fatalf("Expected error to be %v, got %v", tc.expected, err)
			}
		})
	}
}
