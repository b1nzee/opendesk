package auth

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestVerifyPasswordKnownHash(t *testing.T) {
	valid, err := VerifyPassword(
		"SecurePassword123",
		"$argon2id$v=19$m=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
	)

	if err != nil {
		t.Fatalf("Failed to verify password: %v", err)
	}

	if !valid {
		t.Fatalf("Expected password to be valid, but it's invalid")
	}
}

func TestVerifyPasswordMalformedHash(t *testing.T) {
	testCases := []struct {
		name string
		hash string
	}{
		{
			name: "Empty hash",
			hash: "",
		},
		{
			name: "Plaintext password",
			hash: "SecurePassword123",
		},
		{
			name: "Too few components",
			hash: "$argon2id$v=19",
		},
		{
			name: "Too many components",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$salt$key$extra",
		},
		{
			name: "Missing leading delimiter",
			hash: "argon2id$v=19$m=65536,t=3,p=1$salt$key",
		},
		{
			name: "Invalid leading component",
			hash: "invalid$argon2id$v=19$m=65536,t=3,p=1$salt$key",
		},
		{
			name: "Invalid algorithm",
			hash: "$argon2i$v=19$m=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Invalid version",
			hash: "$argon2id$v=16$m=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Missing parameter",
			hash: "$argon2id$v=19$m=65536,t=3$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Extra parameter",
			hash: "$argon2id$v=19$m=65536,t=3,p=1,x=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Invalid parameter name",
			hash: "$argon2id$v=19$x=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Non-numeric memory",
			hash: "$argon2id$v=19$m=abc,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Negative memory",
			hash: "$argon2id$v=19$m=-1,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Memory integer overflow",
			hash: "$argon2id$v=19$m=4294967296,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Memory below minimum",
			hash: "$argon2id$v=19$m=19455,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Memory above maximum",
			hash: "$argon2id$v=19$m=131073,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Iterations below minimum",
			hash: "$argon2id$v=19$m=65536,t=1,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Iterations above maximum",
			hash: "$argon2id$v=19$m=65536,t=11,p=1$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Parallelism below minimum",
			hash: "$argon2id$v=19$m=65536,t=3,p=0$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Parallelism above maximum",
			hash: "$argon2id$v=19$m=65536,t=3,p=5$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Parallelism integer overflow",
			hash: "$argon2id$v=19$m=65536,t=3,p=256$T3BlbkRlc2tUZXN0U2FsdA$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Salt too short",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$" +
				base64.RawStdEncoding.EncodeToString(make([]byte, 15)) +
				"$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Empty salt",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$" +
				base64.RawStdEncoding.EncodeToString(make([]byte, 0)) +
				"$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Salt too long",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$" +
				base64.RawStdEncoding.EncodeToString(make([]byte, 17)) +
				"$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Empty derived key",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$" +
				base64.RawStdEncoding.EncodeToString(make([]byte, 0)),
		},
		{
			name: "Derived key too short",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$" +
				base64.RawStdEncoding.EncodeToString(make([]byte, 31)),
		},
		{
			name: "Derived key too long",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$" +
				base64.RawStdEncoding.EncodeToString(make([]byte, 33)),
		},
		{
			name: "Invalid salt encoding",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$!!!$SvGlhVTC4DZ5qBGi9h3fI5RfZ2rMjsrVffCTawlAbag",
		},
		{
			name: "Invalid derived key encoding",
			hash: "$argon2id$v=19$m=65536,t=3,p=1$T3BlbkRlc2tUZXN0U2FsdA$!!!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			valid, err := VerifyPassword("", tc.hash)

			if !errors.Is(err, ErrInvalidPasswordHash) {
				t.Fatalf("expected ErrInvalidPasswordHash, got %v", err)
			}

			if valid {
				t.Fatal("Expected the password verification to fail")
			}
		})
	}
}

func TestVerifyPasswordIncorrectPassword(t *testing.T) {
	hash, err := HashPassword("SecurePassword123")

	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	valid, err := VerifyPassword("IncorrectPassword123", hash)

	if err != nil {
		t.Fatalf("Failed to verify password: %v", err)
	}

	if valid {
		t.Error("expected incorrect password to fail verification")
	}
}

func TestVerifyPasswordCorrectPassword(t *testing.T) {
	password := "SecurePassword123"

	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	valid, err := VerifyPassword(password, hash)

	if err != nil {
		t.Fatalf("Failed to verify password: %v", err)
	}

	if !valid {
		t.Error("expected correct password to pass verification")
	}
}

func TestHashPasswordUniqueSalt(t *testing.T) {
	password := "SecurePassword123"

	hashA, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Failed to hash password (A): %v", err)
	}

	hashB, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Failed to hash password (B): %v", err)
	}

	if hashA == hashB {
		t.Fatalf("Both password hashes match")
	}

	saltA := strings.Split(hashA, "$")
	saltB := strings.Split(hashB, "$")

	if len(saltA) != 6 || len(saltB) != 6 {
		t.Fatal("Expected both hashes to contain six components")
	}

	if saltA[4] == saltB[4] {
		t.Fatalf("Both password salts match")
	}
}

func TestHashPassword(t *testing.T) {
	password := "SecurePassword123"

	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == "" {
		t.Fatal("Password hash is empty")
	}

	if hash == password {
		t.Fatal("Plain password matches the hash")
	}

	parts := strings.Split(hash, "$")

	if len(parts) != 6 {
		t.Fatalf("Expected 6 hash components, got %d", len(parts))
	}

	if parts[0] != "" {
		t.Fatalf("Expected an empty string, got %q", parts[0])
	}

	if parts[1] != "argon2id" {
		t.Fatalf("Expected argon2id algorithm, got %q", parts[1])
	}

	if parts[2] != "v=19" {
		t.Fatalf("Expected v=19, got: %q", parts[2])
	}

	if parts[3] != "m=65536,t=3,p=1" {
		t.Fatalf("Expected m=65536,t=3,p=1, got %q", parts[3])
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])

	if err != nil {
		t.Fatalf("Failed to decode salt: %v", err)
	}

	if len(salt) != 16 {
		t.Fatalf("Decoded salt isn't 16 bytes, got: %d", len(salt))
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])

	if err != nil {
		t.Fatalf("Failed to decode key: %v", err)
	}

	if len(key) != 32 {
		t.Fatalf("Decoded key isn't 32 bytes, got %d", len(key))
	}
}
