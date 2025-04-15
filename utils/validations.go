package utils

import (
	"regexp"

	"platform.zone01.gr/git/ychaniot/forum/config"
)

func ValidateEmail(email string) error {
	// Email validation
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return config.ErrInvalidEmail
	}

	return nil
}

// ValidateUsername checks if the username meets the requirements
func ValidateUsername(username string) error {
	// Check length
	if len(username) < config.MIN_USERNAME_LEN || len(username) > config.MAX_USERNAME_LEN {
		return config.ErrInvalidUsername
	}

	// Username character validation (alphanumeric and underscore only)
	usernameRegex := regexp.MustCompile("^[a-zA-Z0-9_]+$")
	if !usernameRegex.MatchString(username) {
		return config.ErrInvalidUsername
	}

	return nil
}

func ValidatePassword(password string) error {
	// Password validation
	if len(password) < config.MIN_PASSWORD_LEN || len(password) > config.MAX_PASSWORD_LEN {
		return config.ErrInvalidPassword
	}

	// Check password complexity
	hasUppercase := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLowercase := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password)

	if !(hasUppercase && hasLowercase && hasNumber && hasSpecial) {
		return config.ErrInvalidPassword
	}

	return nil
}

// ValidateContent checks if the content meets length requirements
func ValidateContent(content string) error {
	// Check if content is empty
	if content == "" {
		return config.ErrContentEmpty
	}

	// Check content length
	if len(content) < config.MIN_CONTENT_LEN {
		return config.ErrContentTooShort
	}

	if len(content) > config.MAX_CONTENT_LEN {
		return config.ErrContentTooLong
	}

	return nil
}
