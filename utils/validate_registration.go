package utils

import (
	"errors"
	"regexp"
)

const (
	minUsernameLen = 3
	maxUsernameLen = 15
	minPasswordLen = 6
	maxPasswordLen = 16
)

func ValidateUsername(username string) error {
	// Username validation
	if len(username) < minUsernameLen || len(username) > maxUsernameLen {
		return errors.New("Username must be between 3 and 30 characters long")

	}

	// Username character validation (alphanumeric and underscore only)
	usernameRegex := regexp.MustCompile("^[a-zA-Z0-9_]+$")
	if !usernameRegex.MatchString(username) {
		return errors.New("Username can only contain alphanumeric characters and underscores")
	}

	return nil
}

func ValidateEmail(email string) error {
	// Email validation
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return errors.New("Invalid email format")
	}

	return nil
}

func ValidatePassword(password string) error {
	// Password validation
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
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
