package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

var ErrInvalidPasswordHash = errors.New("invalid password hash")

func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 {
		return false, ErrInvalidPasswordHash
	}

	if parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false, ErrInvalidPasswordHash
	}

	parameters := strings.Split(parts[3], ",")

	if len(parameters) != 3 {
		return false, ErrInvalidPasswordHash
	}

	name, value, found := strings.Cut(parameters[0], "=")

	if !found || name != "m" {
		return false, ErrInvalidPasswordHash
	}

	memory, err := strconv.ParseUint(value, 10, 32)

	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	name, value, found = strings.Cut(parameters[1], "=")

	if !found || name != "t" {
		return false, ErrInvalidPasswordHash
	}

	iterations, err := strconv.ParseUint(value, 10, 32)

	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	name, value, found = strings.Cut(parameters[2], "=")

	if !found || name != "p" {
		return false, ErrInvalidPasswordHash
	}

	parallelism, err := strconv.ParseUint(value, 10, 8)

	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	if memory < 19456 || memory > 131072 {
		return false, ErrInvalidPasswordHash
	}

	if iterations < 2 || iterations > 10 {
		return false, ErrInvalidPasswordHash
	}

	if parallelism < 1 || parallelism > 4 {
		return false, ErrInvalidPasswordHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])

	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	if len(salt) != 16 {
		return false, ErrInvalidPasswordHash
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])

	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	if len(key) != 32 {
		return false, ErrInvalidPasswordHash
	}

	computedKey := argon2.IDKey(
		[]byte(password),
		salt,
		uint32(iterations),
		uint32(memory),
		uint8(parallelism),
		32,
	)

	return subtle.ConstantTimeCompare(key, computedKey) == 1, nil
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate 16-byte salt: %w", err)
	}

	key := argon2.IDKey([]byte(password), salt, 3, 64*1024, 1, 32)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(key)

	encoded := fmt.Sprintf(
		"$argon2id$v=19$m=65536,t=3,p=1$%s$%s",
		encodedSalt,
		encodedHash,
	)

	return encoded, nil
}
