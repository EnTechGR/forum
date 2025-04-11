package utils

import (
	"forum/config"
	"regexp"
)

func ValidatePassword(password string) error {
	// Password validation using configuration
	minPasswordLen := config.Config.Auth.MinPasswordLen
	maxPasswordLen := config.Config.Auth.MaxPasswordLen
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return config.ErrPasswordLen
	}

	// Check password complexity
	hasUppercase := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLowercase := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password)

	if !(hasUppercase && hasLowercase && hasNumber && hasSpecial) {
		return config.ErrPasswordComplexity
	}

	return nil
}
