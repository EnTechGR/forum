package utils

import (
	"forum/config"
	"regexp"
)

const (
	MIN_PASSWORD_LEN = 8
	MAX_PASSWORD_LEN = 19
)

func ValidatePassword(password string) error {
	// Password validation
	if len(password) < MIN_PASSWORD_LEN || len(password) > MAX_PASSWORD_LEN {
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
