package utils

import (
	"forum/config"
	"regexp"
)

func ValidateUsername(username string) error {
	// Username validation using configuration
	minUsernameLen := config.Config.Auth.MinUsernameLen
	maxUsernameLen := config.Config.Auth.MaxUsernameLen

	if len(username) < minUsernameLen || len(username) > maxUsernameLen {
		return config.ErrUsernameLen

	}

	// Username character validation (alphanumeric and underscore only)
	usernameRegex := regexp.MustCompile("^[a-zA-Z0-9_]+$")
	if !usernameRegex.MatchString(username) {
		return config.ErrUsernameChar
	}

	return nil
}
