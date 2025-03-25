package utils

import (
	"forum/config"
	"regexp"
)

func ValidateUsername(username string) error {
	// Username validation
	if len(username) < config.MIN_USERNAME_LEN || len(username) > config.MAX_USERNAME_LEN {
		return config.ErrUsernameLen

	}

	// Username character validation (alphanumeric and underscore only)
	usernameRegex := regexp.MustCompile("^[a-zA-Z0-9_]+$")
	if !usernameRegex.MatchString(username) {
		return config.ErrUsernameChar
	}

	return nil
}
