package utils

import (
	"forum/config"
	"regexp"
)

const (
	MIN_USERNAME_LEN = 3
	MAX_USERNAME_LEN = 15
)

func ValidateUsername(username string) error {
	// Username validation
	if len(username) < MIN_USERNAME_LEN || len(username) > MAX_USERNAME_LEN {
		return config.ErrUsernameLen

	}

	// Username character validation (alphanumeric and underscore only)
	usernameRegex := regexp.MustCompile("^[a-zA-Z0-9_]+$")
	if !usernameRegex.MatchString(username) {
		return config.ErrUsernameChar
	}

	return nil
}
