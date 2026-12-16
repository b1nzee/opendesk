package validation

import "regexp"

var alphanumeric = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func IsValidUsername(username string) bool {
	if len(username) > 32 || len(username) < 3 {
		return false
	}

	return alphanumeric.MatchString(username)
}
