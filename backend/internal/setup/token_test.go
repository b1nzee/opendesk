package setup

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"testing"
	"time"
)

func TestValidateSetupToken(t *testing.T) {
	now := time.Date(2026, time.December, 18, 12, 0, 0, 0, time.UTC)

	validToken, err := GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate valid token: %v", err)
	}

	validHash := HashSetupToken(validToken)

	testCases := []struct {
		name       string
		token      string
		storedHash []byte
		expiresAt  time.Time
		expected   bool
	}{
		{
			name:       "Valid token",
			token:      validToken,
			storedHash: validHash[:],
			expiresAt:  now.Add(time.Hour),
			expected:   true,
		},
		{
			name:       "Wrong token",
			token:      "incorrect-token",
			storedHash: validHash[:],
			expiresAt:  now.Add(time.Hour),
			expected:   false,
		},
		{
			name:       "Empty token",
			token:      "",
			storedHash: validHash[:],
			expiresAt:  now.Add(time.Hour),
			expected:   false,
		},
		{
			name:       "Missing hash",
			token:      validToken,
			storedHash: nil,
			expiresAt:  now.Add(time.Hour),
			expected:   false,
		},
		{
			name:       "Short hash",
			token:      validToken,
			storedHash: validHash[:16],
			expiresAt:  now.Add(time.Hour),
			expected:   false,
		},
		{
			name:       "Expired token",
			token:      validToken,
			storedHash: validHash[:],
			expiresAt:  now.Add(-time.Minute),
			expected:   false,
		},
		{
			name:       "Exact expiration",
			token:      validToken,
			storedHash: validHash[:],
			expiresAt:  now,
			expected:   false,
		},
		{
			name:       "Zero expiration",
			token:      validToken,
			storedHash: validHash[:],
			expiresAt:  time.Time{},
			expected:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ValidateSetupToken(
				tc.token,
				tc.storedHash,
				tc.expiresAt,
				now,
			)

			if result != tc.expected {
				t.Fatalf("Expected validation result %t, got %t", tc.expected, result)
			}
		})
	}
}

func TestVerifySetupToken(t *testing.T) {
	validToken, err := GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate valid setup token: %v", err)
	}

	validHash := HashSetupToken(validToken)

	invalidToken, err := GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate invalid setup token: %v", err)
	}

	testCases := []struct {
		name     string
		token    string
		expected bool
	}{
		{
			name:     "Valid token",
			token:    validToken,
			expected: true,
		},
		{
			name:     "Invalid token",
			token:    invalidToken,
			expected: false,
		},
		{
			name:     "Empty token",
			token:    "",
			expected: false,
		},
		{
			name:     "Modified token",
			token:    validToken + "a",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := VerifySetupToken(tc.token, validHash)

			if result != tc.expected {
				t.Fatalf(
					"Didn't produce expected value of %t, got %t",
					tc.expected,
					result,
				)
			}
		})
	}
}

func TestHashSetupToken(t *testing.T) {
	tokenA, err := GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token A: %v", err)
	}

	hashedA := HashSetupToken(tokenA)
	hashedB := HashSetupToken(tokenA)

	if hashedA != hashedB {
		t.Fatalf("Expected hash A and hash B to be identical, but they're not")
	}

	tokenB, err := GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token B: %v", err)
	}

	hashedC := HashSetupToken(tokenB)

	if hashedA == hashedC {
		t.Fatalf("Expected hash A and hash C to differ, but they're identical")
	}

	hashedD := HashSetupToken("abc")
	expected, err := hex.DecodeString("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")

	if err != nil {
		t.Fatalf("Failed to decode expected SHA-256 digest: %v", err)
	}

	if !bytes.Equal(hashedD[:], expected) {
		t.Fatalf("SHA-256 digest does not match expected value")
	}
}

func TestGenerateSetupToken(t *testing.T) {
	tokenA, err := GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token A: %v", err)
	}

	decoded, err := base64.RawURLEncoding.DecodeString(tokenA)

	if err != nil {
		t.Fatalf("Failed to decode setup token A: %v", err)
	}

	if len(decoded) != 32 {
		t.Fatalf("The decoded token isn't 32 bytes long, got: %d", len(decoded))
	}

	tokenB, err := GenerateSetupToken()

	if err != nil {
		t.Fatalf("Failed to generate setup token B: %v", err)
	}

	if tokenA == tokenB {
		t.Fatalf("The two generated tokens match")
	}
}
