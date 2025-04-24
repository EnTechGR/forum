package utils

import (
	"regexp"

	"platform.zone01.gr/git/ychaniot/forum/config"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
)

func ValidatePassword(password string) error {
	// Password validation using configuration
	minPasswordLen := config.Config.MinPasswordLen
	maxPasswordLen := config.Config.MaxPasswordLen
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return errors.ErrPasswordLen
	}

	// Check password complexity
	hasUppercase := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLowercase := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password)

	if !(hasUppercase && hasLowercase && hasNumber && hasSpecial) {
		return errors.ErrPasswordComplexity
	}

	return nil
}
