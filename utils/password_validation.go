package utils

import (
	"errors"
	"regexp"
)

const (
	MIN_PASSWORD_LEN = 6
	MAX_PASSWORD_LEN = 16
)

func ValidatePassword(password string) error {
	// Password validation
	if len(password) < MIN_PASSWORD_LEN || len(password) > MAX_PASSWORD_LEN {
		return errors.New("Password must be at least 8 characters long")
	}

	// Check password complexity
	hasUppercase := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLowercase := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password)

	if !(hasUppercase && hasLowercase && hasNumber && hasSpecial) {
		return errors.New("Password must contain uppercase, lowercase, number, and special character")
	}

	return nil
}
