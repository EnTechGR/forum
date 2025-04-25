package utils

import (
	"regexp"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
)

func ValidateUsername(username string) error {
	// Username validation using configuration
	minUsernameLen := config.Config.MinUsernameLen
	maxUsernameLen := config.Config.MaxUsernameLen

	if len(username) < minUsernameLen || len(username) > maxUsernameLen {
		return errors.ErrUsernameLen

	}

	// Username character validation (alphanumeric and underscore only)
	usernameRegex := regexp.MustCompile("^[a-zA-Z0-9_]+$")
	if !usernameRegex.MatchString(username) {
		return errors.ErrUsernameChar
	}

	return nil
}
