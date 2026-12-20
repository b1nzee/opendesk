package setup

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"time"
)

func GenerateSetupToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func HashSetupToken(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}

func VerifySetupToken(token string, expectedHash [32]byte) bool {
	hashed := HashSetupToken(token)

	return subtle.ConstantTimeCompare(hashed[:], expectedHash[:]) == 1
}

func ValidateSetupToken(
	token string,
	storedHash []byte,
	expiresAt time.Time,
	now time.Time,
) bool {
	if token == "" {
		return false
	}

	if !now.Before(expiresAt) {
		return false
	}

	if len(storedHash) != 32 {
		return false
	}

	var expectedHash [32]byte
	copy(expectedHash[:], storedHash)

	return VerifySetupToken(token, expectedHash)
}
