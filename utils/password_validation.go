package utils

import (
	"forum/config"
	"regexp"
)

func ValidatePassword(password string) error {
	// Password validation
	if len(password) < config.MIN_PASSWORD_LEN || len(password) > config.MAX_PASSWORD_LEN {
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
