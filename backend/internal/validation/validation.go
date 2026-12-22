package validation

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var alphanumeric = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+$`)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 128
)

func IsValidUsername(username string) bool {
	if len(username) > 32 || len(username) < 3 {
		return false
	}

	if strings.TrimSpace(username) == "" {
		return false
	}

	return alphanumeric.MatchString(username)
}

func IsValidEmail(email string) bool {
	if strings.TrimSpace(email) == "" {
		return false
	}

	return emailRegex.MatchString(email)
}

func IsValidDisplayName(displayName string) bool {
	if len(displayName) > 50 || len(displayName) < 3 {
		return false
	}

	if strings.TrimSpace(displayName) == "" {
		return false
	}

	return true
}

func IsValidPassword(password string) bool {
	length := utf8.RuneCountInString(password)

	if length < MinPasswordLength || length > MaxPasswordLength {
		return false
	}

	var lower, upper, number bool

	for _, r := range password {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			number = true
		}
	}

	if !lower || !upper || !number {
		return false
	}

	return true
}
